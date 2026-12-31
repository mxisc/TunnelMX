package main

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hashicorp/yamux"
)

type device struct {
	Name   string
	Hash   string
	Review string `json:",omitempty"`
	Paused bool   `json:",omitempty"`
}

type route struct {
	Name     string `json:",omitempty"`
	Device   string
	Target   string
	Revision string
	Token    string `json:",omitempty"`
	Paused   bool   `json:",omitempty"`
}

type state struct {
	DisableGuestPassword bool                    `json:",omitempty"`
	Social               map[string]socialConfig `json:",omitempty"`
	Guests               map[string]guestAccount `json:",omitempty"`
	Pipeline             *pipelineSettings       `json:",omitempty"`
	Update               *updateSettings         `json:",omitempty"`
	BruteForce           *bruteForceSettings     `json:",omitempty"`
	Notify               *notifySettings         `json:",omitempty"`
	Admin                string
	Domain               string
	AdminHash            string
	ViewerHash           string
	Devices              map[string]device
	Routes               map[string]route
	Builds               map[string]buildJob `json:",omitempty"`
	Sessions             map[string]ticket   `json:",omitempty"`
}

type ticket struct {
	GuestID string
	Scope   string
	Actor   string `json:",omitempty"`
	Expires time.Time
}

type authChallenge struct {
	Scope   string
	Expires time.Time
}

type activeStreamMeta struct {
	Route      string
	SessionKey string
}

type deviceTunnel struct {
	session          *yamux.Session
	transport        *http.Transport
	proxy            *httputil.ReverseProxy
	version          string
	platform         string
	peerIP           string
	localTLS         bool
	connectedAt      time.Time
	lastUpdateNotice string
	connMu           sync.Mutex
	activeConns      map[net.Conn]activeStreamMeta
}

func (t *deviceTunnel) activeConnCount() int {
	if t == nil {
		return 0
	}
	t.connMu.Lock()
	n := len(t.activeConns)
	t.connMu.Unlock()
	return n
}

type trackedConn struct {
	net.Conn
	onClose func()
	once    sync.Once
}

func (c *trackedConn) Close() error {
	c.once.Do(c.onClose)
	return c.Conn.Close()
}

func (t *deviceTunnel) trackConn(conn net.Conn) net.Conn {
	return t.trackStream(conn, "", "")
}

func (t *deviceTunnel) trackStream(conn net.Conn, routeHost, sessionKey string) net.Conn {
	if t == nil || conn == nil {
		return conn
	}
	t.connMu.Lock()
	if t.activeConns == nil {
		t.activeConns = make(map[net.Conn]activeStreamMeta)
	}
	t.activeConns[conn] = activeStreamMeta{Route: routeHost, SessionKey: sessionKey}
	t.connMu.Unlock()
	return &trackedConn{
		Conn: conn,
		onClose: func() {
			t.connMu.Lock()
			delete(t.activeConns, conn)
			t.connMu.Unlock()
		},
	}
}

func (t *deviceTunnel) closeMatchingStreams(match func(activeStreamMeta) bool) {
	if t == nil {
		return
	}
	t.connMu.Lock()
	var conns []net.Conn
	for c, meta := range t.activeConns {
		if match(meta) {
			conns = append(conns, c)
			delete(t.activeConns, c)
		}
	}
	t.connMu.Unlock()
	for _, c := range conns {
		_ = c.Close()
	}
}

func (t *deviceTunnel) closeRouteStreams(routeHost string) {
	if routeHost == "" {
		return
	}
	t.closeMatchingStreams(func(meta activeStreamMeta) bool {
		return meta.Route == routeHost
	})
}

func (t *deviceTunnel) closeActiveStreams() {
	if t == nil {
		return
	}
	if t.transport != nil {
		t.transport.CloseIdleConnections()
	}
	t.connMu.Lock()
	conns := make([]net.Conn, 0, len(t.activeConns))
	for c := range t.activeConns {
		conns = append(conns, c)
	}
	t.activeConns = nil
	t.connMu.Unlock()
	for _, c := range conns {
		_ = c.Close()
	}
}

func (t *deviceTunnel) close() {
	if t == nil {
		return
	}
	t.closeActiveStreams()
	if t.session != nil {
		_ = t.session.Close()
	}
}

type app struct {
	oauthClient    *http.Client
	updateClient   *http.Client
	notifyClient   *http.Client
	socialFlows    map[string]socialFlow
	build          *buildService
	audit          *auditStore
	brute          *bruteGuard
	updateState    updateCache
	updateChecking atomic.Bool
	restartFn      func(string, []string) error
	saveMu         sync.Mutex
	mu             sync.RWMutex
	data           state
	routeTargets   map[string]*url.URL
	file           string
	admin          string
	domain         string
	tunnels        map[string]*deviceTunnel
	deviceLastSeen map[string]time.Time
	offlineTimers  map[string]*time.Timer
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
	tickets := make(map[string]ticket)
	now := time.Now()
	for hash, value := range data.Sessions {
		if !strings.HasPrefix(value.Scope, "grant:") && now.Before(value.Expires) {
			tickets[hash] = value
		}
	}
	return &app{
		socialFlows:    make(map[string]socialFlow),
		oauthClient:    &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		updateClient:   newUpdateHTTPClient(),
		notifyClient:   &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		build:          configuredBuildService(data.Pipeline),
		audit:          newAuditStore(path),
		brute:          newBruteGuard(),
		data:           data,
		routeTargets:   buildRouteTargets(data.Routes),
		file:           path,
		admin:          data.Admin,
		domain:         data.Domain,
		tunnels:        make(map[string]*deviceTunnel),
		deviceLastSeen: make(map[string]time.Time),
		offlineTimers:  make(map[string]*time.Timer),
		tickets:        tickets,
		authChallenges: make(map[string]authChallenge),
		loginSlots:     make(chan struct{}, 4),
		enrollLimiter:  newRateLimiter(15, time.Minute),
		oauthLimiter:   newRateLimiter(30, time.Minute),
		loginLimiter:   newRateLimiter(30, time.Minute),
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

func buildRouteTargets(routes map[string]route) map[string]*url.URL {
	targets := make(map[string]*url.URL, len(routes))
	for host, mapping := range routes {
		if target, err := targetURL(mapping.Target); err == nil {
			targets[host] = target
		}
	}
	return targets
}

func (a *app) writeStateFile(data state) error {
	if a.file == "" {
		return nil
	}
	temp, err := writeState(a.file, data)
	if err != nil {
		return err
	}
	defer os.Remove(temp)
	return os.Rename(temp, a.file)
}

// commitState must be called with a.saveMu held and a.mu unlocked.
func (a *app) commitState(data state) error {
	if err := a.writeStateFile(data); err != nil {
		return err
	}
	targets := buildRouteTargets(data.Routes)
	a.mu.Lock()
	a.data = data
	a.routeTargets = targets
	a.mu.Unlock()
	return nil
}

func (a *app) snapshotSessionsLocked(now time.Time) map[string]ticket {
	var sessions map[string]ticket
	for hash, value := range a.tickets {
		if !strings.HasPrefix(value.Scope, "grant:") && now.Before(value.Expires) {
			if sessions == nil {
				sessions = make(map[string]ticket)
			}
			sessions[hash] = value
		}
	}
	return sessions
}

// issueSession must be called with a.saveMu held and a.mu unlocked.
func (a *app) issueSession(scope string, duration time.Duration, guestID string) string {
	return a.issueSessionWithActor(scope, duration, guestID, "")
}

// issueSessionWithActor must be called with a.saveMu held and a.mu unlocked.
func (a *app) issueSessionWithActor(scope string, duration time.Duration, guestID, actor string) string {
	now := time.Now()
	a.mu.Lock()
	if len(a.tickets) >= 512 {
		for key, value := range a.tickets {
			if !now.Before(value.Expires) {
				delete(a.tickets, key)
			}
		}
		if len(a.tickets) >= 4096 {
			a.mu.Unlock()
			return ""
		}
	}
	id := secret()
	a.tickets[digest(id)] = ticket{Scope: scope, Expires: now.Add(duration), GuestID: guestID, Actor: actor}
	data := a.data
	data.Sessions = a.snapshotSessionsLocked(now)
	a.mu.Unlock()
	if err := a.commitState(data); err != nil {
		log.Printf("persist sessions: %v", err)
	}
	return id
}

// revokeSession must be called with a.saveMu held and a.mu unlocked.
func (a *app) revokeSession(id string) {
	if id == "" {
		return
	}
	key := digest(id)
	a.mu.Lock()
	_, ok := a.tickets[key]
	if !ok {
		a.mu.Unlock()
		return
	}
	delete(a.tickets, key)
	data := a.data
	data.Sessions = a.snapshotSessionsLocked(time.Now())
	a.mu.Unlock()
	if err := a.commitState(data); err != nil {
		log.Printf("persist sessions: %v", err)
	}
}

func (a *app) lookupTicket(id string) (ticket, bool) {
	if id == "" {
		return ticket{}, false
	}
	value, ok := a.tickets[digest(id)]
	return value, ok
}

func (a *app) issueGrantLocked(scope string, duration time.Duration, guestID string) string {
	return a.issueGrantWithActorLocked(scope, duration, guestID, "")
}

func (a *app) issueGrantWithActorLocked(scope string, duration time.Duration, guestID, actor string) string {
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
	a.tickets[digest(id)] = ticket{Scope: scope, Expires: now.Add(duration), GuestID: guestID, Actor: actor}
	return id
}

func (a *app) validClientSessionLocked(id string) (ticket, string, bool) {
	if id == "" {
		return ticket{}, "", false
	}
	key := digest(id)
	value, ok := a.tickets[key]
	if !ok || !time.Now().Before(value.Expires) {
		return ticket{}, "", false
	}
	if value.Scope != "client" && value.Scope != "client:admin" {
		return ticket{}, "", false
	}
	if value.GuestID != "" && !a.guestAllowed(value.GuestID) {
		return ticket{}, "", false
	}
	return value, key, true
}

func (a *app) closeSessionStreams(sessionKeys map[string]struct{}) {
	if len(sessionKeys) == 0 {
		return
	}
	a.mu.RLock()
	tunnels := make([]*deviceTunnel, 0, len(a.tunnels))
	for _, tunnel := range a.tunnels {
		tunnels = append(tunnels, tunnel)
	}
	a.mu.RUnlock()
	for _, tunnel := range tunnels {
		tunnel.closeMatchingStreams(func(meta activeStreamMeta) bool {
			if meta.SessionKey == "" {
				return false
			}
			_, ok := sessionKeys[meta.SessionKey]
			return ok
		})
	}
}

func (a *app) closeAllClientSessionStreams() {
	a.mu.RLock()
	tunnels := make([]*deviceTunnel, 0, len(a.tunnels))
	for _, tunnel := range a.tunnels {
		tunnels = append(tunnels, tunnel)
	}
	a.mu.RUnlock()
	for _, tunnel := range tunnels {
		tunnel.closeMatchingStreams(func(meta activeStreamMeta) bool {
			return meta.SessionKey != ""
		})
	}
}

func (a *app) valid(id, scope string, consume bool) bool {
	if id == "" {
		return false
	}
	key := digest(id)
	value, ok := a.tickets[key]
	if !ok || value.Scope != scope || !time.Now().Before(value.Expires) {
		return false
	}
	if value.GuestID != "" && !a.guestAllowed(value.GuestID) {
		return false
	}
	if consume {
		delete(a.tickets, key)
	}
	return true
}

func (a *app) closeTunnels() {
	a.mu.Lock()
	a.closing = true
	tunnels := a.tunnels
	a.tunnels = make(map[string]*deviceTunnel)
	for id, timer := range a.offlineTimers {
		timer.Stop()
		delete(a.offlineTimers, id)
	}
	a.mu.Unlock()
	for _, tunnel := range tunnels {
		tunnel.close()
	}
}
