package main

import (
	"context"
	"devicehub/internal/host"
	"devicehub/internal/hub"
	"devicehub/internal/worker"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime)
	if len(os.Args) < 2 {
		fmt.Println("DeviceHub " + hub.Version + "\nUsage: devicehub serve | worker | version")
		return
	}
	var e error
	switch os.Args[1] {
	case "version":
		fmt.Println(hub.Version)
	case "serve":
		e = serve(os.Args[2:])
	case "worker":
		e = runWorker(os.Args[2:])
	default:
		e = errors.New("unknown command")
	}
	if e != nil && !errors.Is(e, context.Canceled) {
		log.Fatal(e)
	}
}
func serve(args []string) error {
	f := flag.NewFlagSet("serve", flag.ContinueOnError)
	listen := f.String("listen", "127.0.0.1:8787", "listen address; use TLS reverse proxy for remote access")
	data := f.String("data", "data/hub", "Hub state directory")
	local := f.Bool("local-worker", true, "start an independent local Worker")
	if e := f.Parse(args); e != nil {
		return e
	}
	h, e := hub.New(*data)
	if e != nil {
		return e
	}
	defer h.Store.DB.Close()
	tokenFile := filepath.Join(h.Dir, "admin.token")
	b, e := os.ReadFile(tokenFile)
	if os.IsNotExist(e) {
		b = []byte(hub.RandomToken())
		e = os.WriteFile(tokenFile, b, 0600)
	}
	if e != nil {
		return e
	}
	token := strings.TrimSpace(string(b))
	if len(token) < 24 {
		return errors.New("admin token must have at least 24 characters")
	}
	server := &hub.Server{H: h, Admin: token, AI: hub.AIFromEnv()}
	listener, e := net.Listen("tcp", *listen)
	if e != nil {
		return e
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go h.RunMaintenance(ctx)
	httpServer := &http.Server{Handler: server.Handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 90 * time.Second}
	done := make(chan error, 1)
	go func() { done <- httpServer.Serve(listener) }()
	log.Printf("DeviceHub %s listening at http://%s", hub.Version, listener.Addr())
	log.Printf("Login token file: %s (not printed in logs)", tokenFile)
	if *local {
		if e = startLocal(h, listener.Addr().String()); e != nil {
			log.Printf("Local Worker could not start: %v", e)
		}
	}
	select {
	case e = <-done:
		if e == http.ErrServerClosed {
			return nil
		}
		return e
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdown)
		return nil
	}
}
func startLocal(h *hub.Engine, addr string) error {
	d := host.Snapshot()
	token, e := h.EnsureLocal(d)
	if e != nil {
		return e
	}
	data := filepath.Join(filepath.Dir(h.Dir), "local-worker")
	identityFile := filepath.Join(data, "identity.json")
	hostname, port, e := net.SplitHostPort(addr)
	if e != nil {
		return e
	}
	if hostname == "0.0.0.0" || hostname == "::" {
		hostname = "127.0.0.1"
	}
	endpoint := "http://" + net.JoinHostPort(hostname, port)
	if token != "" {
		if e = worker.WriteJSON(identityFile, worker.Config{ID: "local", Hub: endpoint, Token: token, Name: d.Name}); e != nil {
			return e
		}
	} else {
		var c worker.Config
		b, e := os.ReadFile(identityFile)
		if e != nil {
			return errors.New("local identity missing; restore data/local-worker/identity.json")
		}
		if e = json.Unmarshal(b, &c); e != nil {
			return e
		}
		c.Hub = endpoint
		if e = worker.WriteJSON(identityFile, c); e != nil {
			return e
		}
	}
	// A file lock in the Worker prevents duplicate executors across Hub restarts.
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	cmd := exec.Command(exe, "worker", "--data", data)
	detach(cmd)
	if e = os.MkdirAll(data, 0700); e != nil {
		return e
	}
	out, e := os.OpenFile(filepath.Join(data, "worker.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if e != nil {
		return e
	}
	defer out.Close()
	cmd.Stdout = out
	cmd.Stderr = out
	if e = cmd.Start(); e != nil {
		return e
	}
	return cmd.Process.Release()
}
func runWorker(args []string) error {
	f := flag.NewFlagSet("worker", flag.ContinueOnError)
	endpoint := f.String("hub", "", "Hub URL for first enrollment")
	name := f.String("name", "", "device display name")
	data := f.String("data", "data/worker", "Worker identity and spool directory")
	allowHTTP := f.Bool("allow-insecure-http", false, "explicitly allow trusted-network HTTP; prefer HTTPS")
	if e := f.Parse(args); e != nil {
		return e
	}
	abs, e := filepath.Abs(*data)
	if e != nil {
		return e
	}
	c := worker.Config{Hub: *endpoint, Name: *name, Data: abs}
	if b, e := os.ReadFile(filepath.Join(abs, "identity.json")); e == nil {
		if e = json.Unmarshal(b, &c); e != nil {
			return e
		}
		c.Data = abs
		if *endpoint != "" {
			c.Hub = *endpoint
		}
		if *name != "" {
			c.Name = *name
		}
	}
	u, e := url.Parse(c.Hub)
	if e != nil || u.Host == "" {
		return errors.New("provide a valid --hub URL for first enrollment")
	}
	loopback := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"
	if u.Scheme != "https" && !(u.Scheme == "http" && (loopback || *allowHTTP)) {
		return errors.New("use HTTPS; trusted-network HTTP requires --allow-insecure-http")
	}
	w := worker.New(c)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if c.Token == "" {
		enrollment := os.Getenv("DEVICEHUB_ENROLLMENT_TOKEN")
		if enrollment == "" {
			return errors.New("set DEVICEHUB_ENROLLMENT_TOKEN for first enrollment")
		}
		if e = w.Register(ctx, enrollment); e != nil {
			return e
		}
		log.Printf("Worker enrolled as %s", w.Config.ID)
	}
	log.Printf("Worker identity: %s; task spool: %s", w.Config.ID, abs)
	return w.Run(ctx)
}
