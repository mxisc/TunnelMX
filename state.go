package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/hashicorp/yamux"
)

type device struct {
	Name   string
	Hash   string
	Review string `json:",omitempty"`
}

type route struct {
	Device   string
	Target   string
	Revision string
}

type state struct {
	DisableGuestPassword bool                    `json:",omitempty"`
	Social               map[string]socialConfig `json:",omitempty"`
	Guests               map[string]guestAccount `json:",omitempty"`
	Pipeline             *pipelineSettings       `json:",omitempty"`
	Update               *updateSettings         `json:",omitempty"`
	Admin                string
	Domain               string
	AdminHash            string
	ViewerHash           string
	Devices              map[string]device
	Routes               map[string]route
	Builds               map[string]buildJob `json:",omitempty"`
}

type ticket struct {
	GuestID string
	Scope   string
	Expires time.Time
}

type authChallenge struct {
	Scope   string
	Expires time.Time
}

type deviceTunnel struct {
	session   *yamux.Session
	transport *http.Transport
	version   string
	platform  string
}

func (t *deviceTunnel) close() {
	if t == nil {
		return
	}
	if t.transport != nil {
		t.transport.CloseIdleConnections()
	}
	if t.session != nil {
		_ = t.session.Close()
	}
}

type app struct {
	oauthClient    *http.Client
	updateClient   *http.Client
	socialFlows    map[string]socialFlow
	build          *buildService
	updateState    updateCache
	restartFn      func(string, []string) error
	mu             sync.Mutex
	data           state
	file           string
	admin          string
	domain         string
	tunnels        map[string]*deviceTunnel
	tickets        map[string]ticket
	authChallenges map[string]authChallenge
	loginSlots     chan struct{}
	enrollLimiter  *rateLimiter
	oauthLimiter   *rateLimiter
	loginLimiter   *rateLimiter
	closing        bool
}

func loadApp(path string) (*app, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var data state
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	if data.Devices == nil || data.Routes == nil {
		return nil, errors.New("invalid state")
	}
	return newApp(path, data), nil
}

func newApp(path string, data state) *app {
	return &app{
		socialFlows:    make(map[string]socialFlow),
		oauthClient:    &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		updateClient:   newUpdateHTTPClient(),
		build:          configuredBuildService(data.Pipeline),
		data:          data,
		file:          path,
		admin:         data.Admin,
		domain:        data.Domain,
		tunnels:        make(map[string]*deviceTunnel),
		tickets:        make(map[string]ticket),
		authChallenges: make(map[string]authChallenge),
		loginSlots:     make(chan struct{}, 4),
		enrollLimiter: newRateLimiter(15, time.Minute),
		oauthLimiter:  newRateLimiter(30, time.Minute),
		loginLimiter:  newRateLimiter(30, time.Minute),
	}
}

func createExclusiveFile(path string, raw []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".lanrelay-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	_, err = tmp.Write(raw)
	if err == nil {
		err = tmp.Sync()
	}
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	if err := os.Link(name, path); err == nil || errors.Is(err, os.ErrExist) {
		return err
	}
	// Fallback for filesystems without hard-link support (e.g. FAT32/exFAT/network mounts).
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(raw)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	return errors.Join(writeErr, file.Close())
}

func createState(path string, data state) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return createExclusiveFile(path, append(raw, '\n'))
}

func writeState(path string, data state) (string, error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".lanrelay-*")
	if err != nil {
		return "", err
	}
	name := tmp.Name()
	err = json.NewEncoder(tmp).Encode(data)
	if err == nil {
		err = tmp.Sync()
	}
	err = errors.Join(err, tmp.Close())
	if err != nil {
		_ = os.Remove(name)
		return "", err
	}
	return name, nil
}

func (a *app) save(data state) error {
	temp, err := writeState(a.file, data)
	if err != nil {
		return err
	}
	defer os.Remove(temp)
	if err := os.Rename(temp, a.file); err != nil {
		return err
	}
	a.data = data
	return nil
}

func (a *app) issue(scope string, duration time.Duration) string {
	return a.issueGuest(scope, duration, "")
}

func (a *app) issueGuest(scope string, duration time.Duration, guestID string) string {
	now := time.Now()
	if len(a.tickets) >= 512 {
		for key, value := range a.tickets {
			if !now.Before(value.Expires) {
				delete(a.tickets, key)
			}
		}
		if len(a.tickets) >= 4096 {
			return ""
		}
	}
	id := secret()
	a.tickets[id] = ticket{Scope: scope, Expires: now.Add(duration), GuestID: guestID}
	return id
}

func (a *app) valid(id, scope string, consume bool) bool {
	value, ok := a.tickets[id]
	if !ok || value.Scope != scope || !time.Now().Before(value.Expires) {
		return false
	}
	if value.GuestID != "" && !a.guestAllowed(value.GuestID) {
		return false
	}
	if consume {
		delete(a.tickets, id)
	}
	return true
}

func (a *app) closeTunnels() {
	a.mu.Lock()
	a.closing = true
	tunnels := a.tunnels
	a.tunnels = make(map[string]*deviceTunnel)
	a.mu.Unlock()
	for _, tunnel := range tunnels {
		tunnel.close()
	}
}
