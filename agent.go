package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/hashicorp/yamux"
)

type agentConfig struct {
	Server string `json:"server"`
	Device string `json:"device"`
	Token  string `json:"token"`
	Enroll bool   `json:"enroll,omitempty"`
}

func runAgent(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("agent", flag.ContinueOnError)
	path := flags.String("config", "agent.json", "device configuration downloaded from the control panel")
	bootstrap := flags.String("bootstrap", "", "optional preconfigured registration server")
	if err := flags.Parse(args); err != nil {
		return err
	}
	raw, err := os.ReadFile(*path)
	if errors.Is(err, os.ErrNotExist) && *bootstrap != "" {
		raw, err = bootstrapAgent(*path, *bootstrap)
	}
	if err != nil {
		return err
	}
	var config agentConfig
	if err := json.Unmarshal(raw, &config); err != nil {
		return err
	}
	server, err := url.Parse(config.Server)
	if err != nil || server.Scheme != "https" || server.Hostname() == "" ||
		server.User != nil || server.RawQuery != "" || server.Fragment != "" ||
		(server.Path != "" && server.Path != "/") || config.Device == "" || len(config.Token) != 64 {
		return errors.New("config requires an HTTPS server origin and valid device credentials")
	}
	server.Scheme, server.Path = "wss", internal+"connect"
	if exePath, err := os.Executable(); err == nil {
		cleanupStaleUpdateFiles(exePath)
	}
	syncOpenWrtAssets()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	return reconnect(ctx, client, server.String(), config)
}

func reconnect(ctx context.Context, client *http.Client, address string, config agentConfig) error {
	agentCtx, agentCancel := context.WithCancel(ctx)
	defer agentCancel()
	updateTrigger := make(chan struct{}, 1)
	routesTrigger := make(chan struct{}, 1)
	var updaterWG sync.WaitGroup
	updaterWG.Add(2)
	go func() {
		defer updaterWG.Done()
		runAgentUpdater(agentCtx, agentCancel, client, config, updateTrigger)
	}()
	go func() {
		defer updaterWG.Done()
		runAgentRoutesSync(agentCtx, client, config, routesTrigger)
	}()
	defer updaterWG.Wait()

	triggerRoutes := func() {
		select {
		case routesTrigger <- struct{}{}:
		default:
		}
	}
	triggerUpdate := func() {
		select {
		case updateTrigger <- struct{}{}:
		default:
		}
	}

	wait := time.Second
	enrolled := !config.Enroll
	for agentCtx.Err() == nil {
		start := time.Now()
		var err error
		if !enrolled {
			err = enrollOnce(agentCtx, client, config)
			if err == nil {
				enrolled = true
			}
		}
		if err == nil {
			err = agentSession(agentCtx, client, address, config, triggerRoutes, triggerUpdate, triggerRoutes)
			if config.Enroll && time.Since(start) <= time.Minute {
				enrolled = false
			}
		}
		if agentCtx.Err() != nil {
			break
		}
		if time.Since(start) > time.Minute {
			wait = time.Second
		}
		jittered := wait/2 + rand.N(wait/2)
		log.Printf("tunnel ended (%v); retrying in %s", err, jittered.Round(time.Millisecond))
		timer := time.NewTimer(jittered)
		select {
		case <-agentCtx.Done():
			timer.Stop()
		case <-timer.C:
		}
		wait = min(wait*2, 30*time.Second)
	}
	return nil
}

func runAgentUpdater(ctx context.Context, cancel context.CancelFunc, controlClient *http.Client, config agentConfig, trigger <-chan struct{}) {
	dlClient := &http.Client{
		Timeout:   2 * time.Minute,
		Transport: controlClient.Transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "https" {
				return errors.New("update download redirect must use HTTPS")
			}
			return nil
		},
	}

	interval := 6 * time.Hour
	initial := time.NewTimer(30 * time.Second)
	defer initial.Stop()

	checkAndApply := func(force bool) {
		policy, err := fetchAgentUpdatePolicy(ctx, controlClient, config)
		if err != nil {
			return
		}
		if policy.CheckIntervalMins >= 5 {
			interval = time.Duration(policy.CheckIntervalMins) * time.Minute
		}
		if !policy.Enabled || (!force && !policy.AutoCheck) {
			return
		}
		pubKey, err := resolveVerifyPublicKey(policy.PublicKey)
		if err != nil {
			return
		}
		var manifest updateManifest
		if len(policy.SignedManifest) > 0 {
			manifest, err = verifySignedManifest(policy.SignedManifest, pubKey)
		} else if policy.ManifestURL != "" {
			manifest, _, err = fetchSignedManifest(ctx, dlClient, policy.ManifestURL, pubKey, policy.DownloadProxy)
		} else {
			return
		}
		if err != nil {
			log.Printf("hot-update manifest error: %v", err)
			return
		}
		exePath, err := os.Executable()
		if err != nil {
			return
		}
		updated, err := applyBinaryUpdate(ctx, dlClient, exePath, manifest, policy.DownloadProxy)
		if err != nil {
			log.Printf("hot-update failed: %v", err)
			return
		}
		if !updated {
			return
		}
		log.Printf("hot-update applied (%s -> %s), restarting", appVersion, manifest.Version)
		if err := restartProcess(exePath, os.Args); err != nil {
			log.Printf("hot-update restart failed: %v", err)
			return
		}
		cancel()
	}

	for {
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-initial.C:
			timer.Stop()
			checkAndApply(false)
		case <-trigger:
			timer.Stop()
			checkAndApply(true)
		case <-timer.C:
			checkAndApply(false)
		}
	}
}

func fetchAgentUpdatePolicy(ctx context.Context, client *http.Client, config agentConfig) (updatePolicyResponse, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, config.Server+internal+"update", nil)
	if err != nil {
		return updatePolicyResponse{}, err
	}
	req.Header.Set("Authorization", "Bearer "+config.Token)
	req.Header.Set("X-Lanrelay-Device", config.Device)
	res, err := client.Do(req)
	if err != nil {
		return updatePolicyResponse{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return updatePolicyResponse{}, fmt.Errorf("update policy HTTP %d", res.StatusCode)
	}
	var policy updatePolicyResponse
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&policy); err != nil {
		return updatePolicyResponse{}, err
	}
	return policy, nil
}

const controlRoutesCommand = "__tunnelmx_control__:routes"

func agentRoutesFilePath() string {
	if p := strings.TrimSpace(os.Getenv("LANRELAY_ROUTES_FILE")); p != "" {
		return p
	}
	return filepath.Join(os.TempDir(), "lanrelay-routes.json")
}

func writeAgentRoutesCache(routes []deviceRouteItem) error {
	if routes == nil {
		routes = []deviceRouteItem{}
	}
	raw, err := json.Marshal(routes)
	if err != nil {
		return err
	}
	targetPath := agentRoutesFilePath()
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".lanrelay-routes-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmpName, targetPath); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func fetchAgentRoutes(ctx context.Context, client *http.Client, config agentConfig) ([]deviceRouteItem, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, config.Server+internal+"routes", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+config.Token)
	req.Header.Set("X-Lanrelay-Device", config.Device)
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("routes sync HTTP %d", res.StatusCode)
	}
	var payload deviceRoutesResponse
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&payload); err != nil {
		return nil, err
	}
	return payload.Routes, nil
}

func runAgentRoutesSync(ctx context.Context, controlClient *http.Client, config agentConfig, trigger <-chan struct{}) {
	syncOnce := func() {
		routes, err := fetchAgentRoutes(ctx, controlClient, config)
		if err != nil {
			return
		}
		if err := writeAgentRoutesCache(routes); err != nil {
			log.Printf("write routes cache: %v", err)
		}
	}
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-trigger:
			syncOnce()
		case <-ticker.C:
			syncOnce()
		}
	}
}

const (
	tlsTargetPrefix  = "tls:"
	agentCapLocalTLS = "local-tls"
)

var agentTLSConfig = &tls.Config{
	InsecureSkipVerify: true,
	ClientSessionCache: tls.NewLRUClientSessionCache(128),
	NextProtos:         []string{"http/1.1"},
}

func agentSession(ctx context.Context, client *http.Client, address string, config agentConfig, onConnected, onUpdate, onRoutes func()) error {
	handshake, cancel := context.WithTimeout(ctx, 10*time.Second)
	ws, _, err := websocket.Dial(handshake, address, &websocket.DialOptions{
		HTTPClient: client,
		HTTPHeader: http.Header{
			"Authorization":       {"Bearer " + config.Token},
			"X-Lanrelay-Device":   {config.Device},
			"X-Lanrelay-Version":  {appVersion},
			"X-Lanrelay-Platform": {currentPlatformKey()},
			"X-Lanrelay-Caps":     {agentCapLocalTLS},
		},
	})
	cancel()
	if err != nil {
		return err
	}
	defer ws.CloseNow()
	connection := websocket.NetConn(ctx, ws, websocket.MessageBinary)
	session, err := yamux.Server(connection, muxConfig())
	if err != nil {
		return err
	}
	defer session.Close()
	log.Printf("tunnel connected for device %s", config.Device)
	if onConnected != nil {
		onConnected()
	}
	slots := make(chan struct{}, 256)
	for {
		stream, err := session.AcceptStreamWithContext(ctx)
		if err != nil {
			return err
		}
		select {
		case slots <- struct{}{}:
			go func() {
				defer func() { <-slots }()
				bridgeTarget(ctx, stream, onUpdate, onRoutes)
			}()
		default:
			_ = stream.Close()
		}
	}
}

type targetStream struct {
	net.Conn
	ackMu sync.Mutex
	acked atomic.Bool
}

func (s *targetStream) Read(p []byte) (int, error) {
	if s.acked.Load() {
		return s.Conn.Read(p)
	}
	s.ackMu.Lock()
	if !s.acked.Load() {
		var status [1]byte
		if _, err := io.ReadFull(s.Conn, status[:]); err != nil {
			s.ackMu.Unlock()
			return 0, err
		}
		if status[0] != 0 {
			s.ackMu.Unlock()
			_ = s.Conn.Close()
			return 0, errors.New("agent could not connect to the configured private target")
		}
		s.acked.Store(true)
	}
	s.ackMu.Unlock()
	return s.Conn.Read(p)
}

// Each stream begins with the destination address and a one-byte dial result.
// Write the destination header immediately so HTTP/TLS bytes can pipeline in 0-RTT,
// and consume the one-byte dial status on the first Read.
func openTarget(ctx context.Context, session *yamux.Session, address string) (net.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	stream, err := session.OpenStream()
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { _ = stream.SetDeadline(time.Now()) })
	_ = stream.SetWriteDeadline(time.Now().Add(7 * time.Second))
	_, writeErr := fmt.Fprintln(stream, address)
	_ = stream.SetWriteDeadline(time.Time{})
	if writeErr != nil {
		stop()
		_ = stream.Close()
		return nil, writeErr
	}
	if !stop() || ctx.Err() != nil {
		_ = stream.Close()
		return nil, ctx.Err()
	}
	return &targetStream{Conn: stream}, nil
}

func exchangeTarget(stream net.Conn, address string) error {
	_ = stream.SetDeadline(time.Now().Add(7 * time.Second))
	if _, err := fmt.Fprintln(stream, address); err != nil {
		return err
	}
	var status [1]byte
	if _, err := io.ReadFull(stream, status[:]); err != nil {
		return err
	}
	if status[0] != 0 {
		return errors.New("agent could not connect to the configured private target")
	}
	return nil
}

var (
	streamCopyPool = sync.Pool{
		New: func() any {
			buf := make([]byte, 32<<10)
			return &buf
		},
	}
	headerReaderPool = sync.Pool{
		New: func() any {
			return bufio.NewReaderSize(nil, 128)
		},
	}
)

type writerOnly struct {
	io.Writer
}

func copyPooled(dst io.Writer, src io.Reader) (int64, error) {
	bufPtr := streamCopyPool.Get().(*[]byte)
	defer streamCopyPool.Put(bufPtr)
	return io.CopyBuffer(writerOnly{dst}, src, *bufPtr)
}

func bridgeTarget(ctx context.Context, stream net.Conn, onUpdate, onRoutes func()) {
	defer stream.Close()
	_ = stream.SetReadDeadline(time.Now().Add(7 * time.Second))
	reader := headerReaderPool.Get().(*bufio.Reader)
	reader.Reset(stream)
	defer func() {
		reader.Reset(nil)
		headerReaderPool.Put(reader)
	}()
	line, err := reader.ReadSlice('\n')
	if err != nil {
		return
	}
	address := strings.TrimSuffix(string(line), "\n")
	if address == controlUpdateCommand {
		_, _ = stream.Write([]byte{0})
		if onUpdate != nil {
			onUpdate()
		}
		return
	}
	if address == controlRoutesCommand {
		_, _ = stream.Write([]byte{0})
		if onRoutes != nil {
			onRoutes()
		}
		return
	}
	useTLS := false
	dialAddress := address
	if trimmed, ok := strings.CutPrefix(address, tlsTargetPrefix); ok {
		useTLS = true
		dialAddress = trimmed
	}
	if _, _, err := net.SplitHostPort(dialAddress); err != nil {
		_, _ = stream.Write([]byte{1})
		return
	}
	if _, err := targetURL("http://" + dialAddress); err != nil {
		_, _ = stream.Write([]byte{1})
		return
	}
	dialer := net.Dialer{Timeout: 5 * time.Second}
	target, err := dialer.DialContext(ctx, "tcp", dialAddress)
	if err != nil {
		log.Printf("dial %s: %v", dialAddress, err)
		_, _ = stream.Write([]byte{1})
		return
	}
	defer target.Close()
	if useTLS {
		tlsConn := tls.Client(target, agentTLSConfig)
		tlsCtx, tlsCancel := context.WithTimeout(ctx, 5*time.Second)
		err := tlsConn.HandshakeContext(tlsCtx)
		tlsCancel()
		if err != nil {
			log.Printf("tls handshake %s: %v", dialAddress, err)
			_, _ = stream.Write([]byte{1})
			return
		}
		target = tlsConn
	}
	_ = stream.SetReadDeadline(time.Time{})
	if _, err := stream.Write([]byte{0}); err != nil {
		return
	}
	stop := make(chan struct{})
	go func() {
		var copyErr error
		if buffered := reader.Buffered(); buffered > 0 {
			_, copyErr = io.CopyN(writerOnly{target}, reader, int64(buffered))
		}
		if copyErr == nil {
			_, copyErr = copyPooled(target, stream)
		}
		if cw, ok := target.(interface{ CloseWrite() error }); ok {
			_ = cw.CloseWrite()
		}
		if copyErr != nil {
			_ = target.SetReadDeadline(time.Now())
		}
		close(stop)
	}()
	_, _ = copyPooled(stream, target)
	_ = stream.SetReadDeadline(time.Now())
	_ = target.Close()
	<-stop
}
