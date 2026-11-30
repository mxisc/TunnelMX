package main

import (
	"encoding/json"
	"errors"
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
	Pipeline   *pipelineSettings `json:",omitempty"`
	Admin      string
	Domain     string
	AdminHash  string
	ViewerHash string
	Devices    map[string]device
	Routes     map[string]route
	Builds     map[string]buildJob `json:",omitempty"`
}

type ticket struct {
	Scope   string
	Expires time.Time
}

type app struct {
	build      *buildService
	mu         sync.Mutex
	data       state
	file       string
	admin      string
	domain     string
	tunnels    map[string]*yamux.Session
	tickets    map[string]ticket
	loginSlots chan struct{}
	closing    bool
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
	return &app{
		build: configuredBuildService(data.Pipeline), data: data, file: path, admin: data.Admin, domain: data.Domain, tunnels: make(map[string]*yamux.Session),
		tickets: make(map[string]ticket), loginSlots: make(chan struct{}, 4),
	}, nil
}

func createState(path string, data state) error {
	temp, err := writeState(path, data)
	if err != nil {
		return err
	}
	defer os.Remove(temp)
	return os.Link(temp, path)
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
	a.tickets[id] = ticket{Scope: scope, Expires: now.Add(duration)}
	return id
}

func (a *app) valid(id, scope string, consume bool) bool {
	value, ok := a.tickets[id]
	if !ok || value.Scope != scope || !time.Now().Before(value.Expires) {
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
	a.tunnels = make(map[string]*yamux.Session)
	a.mu.Unlock()
	for _, tunnel := range tunnels {
		_ = tunnel.Close()
	}
}
