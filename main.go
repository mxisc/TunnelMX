package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/hashicorp/yamux"
)

const loginLifetime = 72 * time.Hour
const internal = "/.lanrelay/"

var labelRE = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if len(os.Args) < 2 {
		log.Fatal("usage: lanrelay init|serve|agent|tcp|client|version|keygen|sign-manifest [options]")
	}
	var err error
	switch os.Args[1] {
	case "init":
		err = initialize(os.Args[2:])
	case "serve":
		err = serve(ctx, os.Args[2:])
	case "agent":
		err = runAgent(ctx, os.Args[2:])
	case "tcp":
		err = runTCPProxy(ctx, os.Args[2:])
	case "client":
		err = runClientUI(ctx, os.Args[2:])
	case "version":
		fmt.Println(versionString())
		return
	case "keygen":
		err = runKeygen()
	case "sign-manifest":
		err = runSignManifest(os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		log.Fatal(err)
	}
}

func runKeygen() error {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	fmt.Printf("PUBLIC_KEY=%s\n", base64.StdEncoding.EncodeToString(pub))
	fmt.Printf("PRIVATE_KEY=%s\n", base64.StdEncoding.EncodeToString(priv))
	return nil
}

func runSignManifest(args []string) error {
	flags := flag.NewFlagSet("sign-manifest", flag.ContinueOnError)
	manifestPath := flags.String("manifest", "manifest.json", "input unsigned manifest JSON")
	outPath := flags.String("out", "signed-manifest.json", "output signed manifest JSON")
	keyFlag := flags.String("key", "", "Ed25519 private key (base64, or set LANRELAY_UPDATE_SIGNING_KEY)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	privKey := strings.TrimSpace(*keyFlag)
	if privKey == "" {
		privKey = strings.TrimSpace(os.Getenv("LANRELAY_UPDATE_SIGNING_KEY"))
	}
	if privKey == "" {
		return errors.New("missing signing key: pass -key or set LANRELAY_UPDATE_SIGNING_KEY")
	}
	raw, err := os.ReadFile(*manifestPath)
	if err != nil {
		return err
	}
	signed, err := signUpdateManifest(raw, privKey)
	if err != nil {
		return err
	}
	return os.WriteFile(*outPath, append(signed, '\n'), 0644)
}

func initialize(args []string) error {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	file := flags.String("state", "lanrelay.json", "state file")
	admin := flags.String("admin", "", "control panel hostname")
	domain := flags.String("domain", "", "base domain for wildcard resource hostnames")
	if err := flags.Parse(args); err != nil {
		return err
	}
	data, err := initialState(*admin, *domain, os.Getenv("LANRELAY_ADMIN_PASSWORD"), os.Getenv("LANRELAY_VIEWER_PASSWORD"))
	if err != nil {
		return err
	}
	return createState(*file, data)
}

func serve(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	path := flags.String("state", "lanrelay.json", "state file")
	listen := flags.String("listen", "127.0.0.1:8080", "HTTP listener behind the TLS gateway")
	cert := flags.String("cert", "", "TLS certificate covering the panel and wildcard")
	key := flags.String("key", "", "TLS private key")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if (*cert == "") != (*key == "") {
		return errors.New("configure both -cert and -key")
	}
	if *cert == "" {
		host, _, err := net.SplitHostPort(*listen)
		ip := net.ParseIP(host)
		if err != nil || ip == nil || !ip.IsLoopback() {
			return errors.New("plaintext HTTP may only listen on a loopback IP")
		}
	}
	gateway, err := openGateway(*path)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr: *listen, Handler: gateway, ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout: 90 * time.Second, MaxHeaderBytes: 64 << 10,
	}
	go func() {
		<-ctx.Done()
		gateway.closeTunnels()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
	}()
	if *cert != "" {
		err = server.ListenAndServeTLS(*cert, *key)
	} else {
		err = server.ListenAndServe()
	}
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func validDomain(host string) bool {
	if len(host) > 253 || !strings.Contains(host, ".") || net.ParseIP(host) != nil {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if !labelRE.MatchString(label) {
			return false
		}
	}
	return true
}

func targetURL(raw string) (*url.URL, error) {
	target, err := url.Parse(raw)
	if err != nil || (target.Scheme != "http" && target.Scheme != "https" && target.Scheme != "tcp") ||
		target.User != nil || (target.Path != "" && target.Path != "/") ||
		target.RawQuery != "" || target.ForceQuery || target.Fragment != "" {
		return nil, errors.New("target must be http://, https://, or tcp:// with a private IP, e.g. http://192.168.1.10:5000 or tcp://192.168.1.10:3389")
	}
	ip, err := netip.ParseAddr(target.Hostname())
	if err != nil || ip.Zone() != "" || (!ip.Unmap().IsPrivate() && !ip.Unmap().IsLoopback()) {
		return nil, errors.New("target must use a private or loopback IP address")
	}
	port := target.Port()
	if target.Scheme == "tcp" && port == "" {
		return nil, errors.New("tcp target requires an explicit port, e.g. tcp://192.168.1.10:3389")
	}
	if port != "" {
		if _, err := netip.ParseAddrPort(net.JoinHostPort(ip.String(), port)); err != nil || port == "0" {
			return nil, errors.New("invalid target port")
		}
	}
	return target, nil
}

func secret() string {
	var seed [32]byte
	if _, err := rand.Read(seed[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(seed[:])
}

func digest(s string) string {
	value := sha256.Sum256([]byte(s))
	return hex.EncodeToString(value[:])
}

func muxConfig() *yamux.Config {
	config := yamux.DefaultConfig()
	config.KeepAliveInterval = 15 * time.Second
	config.ConnectionWriteTimeout = 10 * time.Second
	config.StreamOpenTimeout = 10 * time.Second
	config.MaxStreamWindowSize = 2 << 20
	return config
}
