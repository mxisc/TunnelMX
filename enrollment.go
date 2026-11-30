package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func validHex(value string, length int) bool {
	_, err := hex.DecodeString(value)
	return len(value) == length && err == nil
}

func (a *app) enroll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := r.Header.Get("X-Lanrelay-Device")
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || !validHex(id, 24) || !validHex(token, 64) {
		http.Error(w, "invalid device credentials", http.StatusUnauthorized)
		return
	}
	var request struct{ Name string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&request); err != nil || len(request.Name) > 100 || strings.TrimSpace(request.Name) == "" {
		http.Error(w, "invalid device name", http.StatusBadRequest)
		return
	}
	hash := digest(token)
	a.mu.Lock()
	defer a.mu.Unlock()
	entry, exists := a.data.Devices[id]
	if exists {
		if subtle.ConstantTimeCompare([]byte(entry.Hash), []byte(hash)) != 1 || entry.Review == "rejected" {
			http.Error(w, "device rejected", http.StatusForbidden)
			return
		}
		if entry.Review == "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	} else {
		pending := 0
		for _, entry := range a.data.Devices {
			if entry.Review == "pending" {
				pending++
			}
		}
		if pending >= 64 {
			http.Error(w, "device review queue is full", http.StatusTooManyRequests)
			return
		}
		data := a.data
		data.Devices = maps.Clone(data.Devices)
		data.Devices[id] = device{Name: strings.TrimSpace(request.Name), Hash: hash, Review: "pending"}
		if err := a.save(data); err != nil {
			http.Error(w, "failed to persist enrollment", http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Retry-After", "15")
	w.WriteHeader(http.StatusAccepted)
}

func bootstrapAgent(path, bootstrapPath string) ([]byte, error) {
	raw, err := os.ReadFile(bootstrapPath)
	if err != nil {
		return nil, err
	}
	var bootstrap struct{ Server string }
	if err := json.Unmarshal(raw, &bootstrap); err != nil {
		return nil, err
	}
	host, err := url.Parse(bootstrap.Server)
	if err != nil || host.Scheme != "https" || !validDomain(host.Hostname()) ||
		host.Host != host.Hostname() || host.User != nil || host.RawQuery != "" ||
		host.Fragment != "" || host.Path != "" || host.ForceQuery {
		return nil, errors.New("invalid bootstrap server origin")
	}
	raw, err = json.Marshal(agentConfig{
		Server: bootstrap.Server, Device: secret()[:24], Token: secret(), Enroll: true,
	})
	if err != nil {
		return nil, err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".agent-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(raw)
	if err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return nil, err
	}
	if err := os.Link(file.Name(), path); err != nil {
		if errors.Is(err, os.ErrExist) {
			return os.ReadFile(path)
		}
		return nil, err
	}
	return raw, nil
}

func enrollOnce(ctx context.Context, client *http.Client, config agentConfig) error {
	hostname, _ := os.Hostname()
	name := strings.TrimSpace(hostname)
	if len(name) == 0 || len(name) > 68 {
		name = "OpenWrt"
	}
	form, _ := json.Marshal(struct{ Name string }{name + " · " + runtime.GOARCH})
	attempt, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(attempt, http.MethodPost, config.Server+internal+"enroll", bytes.NewReader(form))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+config.Token)
	req.Header.Set("X-Lanrelay-Device", config.Device)
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusNoContent:
		return nil
	case http.StatusAccepted:
		return errors.New("waiting for administrator approval")
	case http.StatusForbidden:
		return errors.New("device registration has been rejected or revoked")
	default:
		return errors.New("enrollment request returned " + res.Status)
	}
}
