package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func durOr(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func main() {
	kumaURL := flag.String("kuma-url", envOr("KUMA_URL", "http://192.168.1.201/metrics"), "Uptime Kuma Prometheus metrics URL")
	kumaUser := flag.String("kuma-user", envOr("KUMA_USER", "root"), "HTTP basic auth user for Uptime Kuma")
	kumaPass := flag.String("kuma-pass", envOr("KUMA_PASS", ""), "HTTP basic auth password/key for Uptime Kuma")
	listen := flag.String("listen", envOr("LISTEN", ":8080"), "HTTP listen address")
	interval := flag.Duration("interval", durOr("POLL_INTERVAL", time.Minute), "poll interval")
	flag.Parse()

	if *kumaPass == "" {
		log.Fatal("KUMA_PASS (or -kuma-pass) is required: the Uptime Kuma API key / basic-auth password")
	}

	st := &poller{client: &http.Client{Timeout: 20 * time.Second}}
	st.cfg = pollerConfig{
		kumaURL:  *kumaURL,
		kumaUser: *kumaUser,
		kumaPass: *kumaPass,
	}

	go func() {
		st.poll()
		for range time.Tick(*interval) {
			st.poll()
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/status", st.handleStatus)
	mux.HandleFunc("/healthz", st.handleHealth)

	log.Printf("poller listening on %s (kuma=%s interval=%s)",
		*listen, *kumaURL, *interval)
	if err := http.ListenAndServe(*listen, mux); err != nil {
		log.Fatal(err)
	}
}

type pollerConfig struct {
	kumaURL  string
	kumaUser string
	kumaPass string
	omlxURL  string
}

type poller struct {
	client *http.Client
	cfg    pollerConfig

	mu      sync.RWMutex
	snap    Snapshot
	ok      bool
	lastErr string
}

func (p *poller) poll() {
	monitors, err := p.fetchKuma()
	if err != nil {
		p.setErr(fmt.Sprintf("kuma: %v", err))
		log.Printf("poll error: %v", err)
		return
	}
	snap := Snapshot{
		GeneratedAt: time.Now().UTC(),
		Monitors:    monitors,
	}
	p.mu.Lock()
	p.snap = snap
	p.ok = true
	p.lastErr = ""
	p.mu.Unlock()
}

func (p *poller) fetchKuma() ([]Monitor, error) {
	req, err := http.NewRequest(http.MethodGet, p.cfg.kumaURL, nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(p.cfg.kumaUser, p.cfg.kumaPass)
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("kuma %s: HTTP %d", p.cfg.kumaURL, resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return ParseKumaMetrics(body)
}

func (p *poller) setErr(msg string) {
	p.mu.Lock()
	p.lastErr = msg
	p.mu.Unlock()
}

func (p *poller) snapshot() (Snapshot, bool, string) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.snap, p.ok, p.lastErr
}

func (p *poller) handleStatus(w http.ResponseWriter, r *http.Request) {
	snap, ok, _ := p.snapshot()
	if !ok {
		http.Error(w, "no successful poll yet", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(snap)
}

func (p *poller) handleHealth(w http.ResponseWriter, r *http.Request) {
	_, ok, lastErr := p.snapshot()
	if !ok {
		http.Error(w, "no successful poll yet: "+lastErr, http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintln(w, "ok")
}
