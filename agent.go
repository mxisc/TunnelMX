package main

import (
	"bufio"
	"context"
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
	"strings"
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
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	return reconnect(ctx, client, server.String(), config)
}

func reconnect(ctx context.Context, client *http.Client, address string, config agentConfig) error {
	wait := time.Second
	for ctx.Err() == nil {
		start := time.Now()
		var err error
		if config.Enroll {
			err = enrollOnce(ctx, client, config)
		}
		if err == nil {
			err = agentSession(ctx, client, address, config)
		}
		if ctx.Err() != nil {
			break
		}
		if time.Since(start) > time.Minute {
			wait = time.Second
		}
		jittered := wait/2 + rand.N(wait/2)
		log.Printf("tunnel ended (%v); retrying in %s", err, jittered.Round(time.Millisecond))
		timer := time.NewTimer(jittered)
		select {
		case <-ctx.Done():
			timer.Stop()
		case <-timer.C:
		}
		wait = min(wait*2, 30*time.Second)
	}
	return nil
}

func agentSession(ctx context.Context, client *http.Client, address string, config agentConfig) error {
	handshake, cancel := context.WithTimeout(ctx, 10*time.Second)
	ws, _, err := websocket.Dial(handshake, address, &websocket.DialOptions{
		HTTPClient: client,
		HTTPHeader: http.Header{
			"Authorization":     {"Bearer " + config.Token},
			"X-Lanrelay-Device": {config.Device},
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
	slots := make(chan struct{}, 64)
	for {
		stream, err := session.AcceptStreamWithContext(ctx)
		if err != nil {
			return err
		}
		select {
		case slots <- struct{}{}:
			go func() {
				defer func() { <-slots }()
				bridgeTarget(ctx, stream)
			}()
		default:
			_ = stream.Close()
		}
	}
}

// Each stream begins with the destination address and a one-byte dial result.
func openTarget(ctx context.Context, session *yamux.Session, address string) (net.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	stream, err := session.OpenStream()
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { _ = stream.SetDeadline(time.Now()) })
	if err := exchangeTarget(stream, address); err != nil {
		stop()
		_ = stream.Close()
		return nil, err
	}
	if !stop() || ctx.Err() != nil {
		_ = stream.Close()
		return nil, ctx.Err()
	}
	_ = stream.SetDeadline(time.Time{})
	return stream, nil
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

func bridgeTarget(ctx context.Context, stream net.Conn) {
	defer stream.Close()
	_ = stream.SetReadDeadline(time.Now().Add(7 * time.Second))
	reader := bufio.NewReaderSize(stream, 128)
	line, err := reader.ReadSlice('\n')
	if err != nil {
		return
	}
	address := strings.TrimSuffix(string(line), "\n")
	if _, _, err := net.SplitHostPort(address); err != nil {
		_, _ = stream.Write([]byte{1})
		return
	}
	if _, err := targetURL("http://" + address); err != nil {
		_, _ = stream.Write([]byte{1})
		return
	}
	dialer := net.Dialer{Timeout: 5 * time.Second}
	target, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		_, _ = stream.Write([]byte{1})
		return
	}
	defer target.Close()
	_ = stream.SetReadDeadline(time.Time{})
	if _, err := stream.Write([]byte{0}); err != nil {
		return
	}
	stop := make(chan struct{})
	go func() {
		_, _ = io.Copy(target, reader)
		_ = target.(*net.TCPConn).CloseWrite()
		close(stop)
	}()
	_, _ = io.Copy(stream, target)
	_ = stream.SetReadDeadline(time.Now())
	_ = target.Close()
	<-stop
}
