package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type kuma struct {
	c      *http.Client
	url    string
	ack    int
	events map[string]json.RawMessage
}

type notification struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	IsDefault bool   `json:"isDefault"`
}

type names []string

func (n *names) String() string     { return strings.Join(*n, ",") }
func (n *names) Set(v string) error { *n = append(*n, v); return nil }

type ackResult struct {
	OK            bool   `json:"ok"`
	Msg           string `json:"msg"`
	MonitorID     int    `json:"monitorID"`
	TokenRequired bool   `json:"tokenRequired"`
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func (k *kuma) get(u string) (string, error) {
	resp, err := k.c.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GET %s: %s: %.200s", u, resp.Status, body)
	}
	return string(body), nil
}

func (k *kuma) post(pkt string) error {
	resp, err := k.c.Post(k.url, "text/plain;charset=UTF-8", bytes.NewBufferString(pkt))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("POST: %s: %.200s", resp.Status, body)
	}
	return nil
}

func (k *kuma) poll() ([]string, error) {
	body, err := k.get(k.url)
	if err != nil {
		return nil, err
	}
	var msgs []string
	for _, p := range strings.Split(body, "\x1e") {
		switch {
		case p == "2":
			if err := k.post("3"); err != nil {
				return nil, err
			}
		case p == "1":
			return nil, errors.New("server closed the session")
		case strings.HasPrefix(p, "42["):
			var ev []json.RawMessage
			var name string
			if json.Unmarshal([]byte(p[2:]), &ev) == nil && len(ev) > 1 && json.Unmarshal(ev[0], &name) == nil {
				k.events[name] = ev[1]
			}
		case strings.HasPrefix(p, "4"):
			msgs = append(msgs, p[1:])
		}
	}
	return msgs, nil
}

func dial(base string) (*kuma, error) {
	k := &kuma{c: &http.Client{Timeout: 60 * time.Second}, events: map[string]json.RawMessage{}}
	u := strings.TrimRight(base, "/") + "/socket.io/?EIO=4&transport=polling"
	body, err := k.get(u)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(body, "0") {
		return nil, fmt.Errorf("unexpected handshake: %.200s", body)
	}
	var open struct {
		Sid string `json:"sid"`
	}
	if err := json.Unmarshal([]byte(body[1:]), &open); err != nil {
		return nil, fmt.Errorf("handshake: %w", err)
	}
	k.url = u + "&sid=" + url.QueryEscape(open.Sid)
	if err := k.post("40"); err != nil {
		return nil, err
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		msgs, err := k.poll()
		if err != nil {
			return nil, err
		}
		for _, m := range msgs {
			if strings.HasPrefix(m, "0") {
				return k, nil
			}
			if strings.HasPrefix(m, "4") {
				return nil, fmt.Errorf("connect refused: %s", m[1:])
			}
		}
	}
	return nil, errors.New("timed out waiting for socket.io connect")
}

func (k *kuma) waitEvent(name string) (json.RawMessage, error) {
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if ev, ok := k.events[name]; ok {
			return ev, nil
		}
		if _, err := k.poll(); err != nil {
			return nil, err
		}
	}
	return nil, fmt.Errorf("timed out waiting for %s", name)
}

func notificationIDs(raw json.RawMessage, want []string) (map[string]bool, error) {
	var list []notification
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("notificationList: %w", err)
	}
	ids := map[string]bool{}
	for _, n := range list {
		if n.IsDefault {
			ids[strconv.Itoa(n.ID)] = true
		}
	}
	for _, w := range want {
		found := false
		for _, n := range list {
			if n.Name == w {
				ids[strconv.Itoa(n.ID)] = true
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("no notification named %q", w)
		}
	}
	return ids, nil
}

func (k *kuma) call(event string, arg any) (ackResult, error) {
	id := k.ack
	k.ack++
	payload, err := json.Marshal([]any{event, arg})
	if err != nil {
		return ackResult{}, err
	}
	if err := k.post("42" + strconv.Itoa(id) + string(payload)); err != nil {
		return ackResult{}, err
	}
	want := "3" + strconv.Itoa(id) + "["
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		msgs, err := k.poll()
		if err != nil {
			return ackResult{}, err
		}
		for _, m := range msgs {
			if !strings.HasPrefix(m, want) {
				continue
			}
			var args []ackResult
			if err := json.Unmarshal([]byte(m[len(want)-1:]), &args); err != nil || len(args) == 0 {
				return ackResult{}, fmt.Errorf("%s: bad ack: %.200s", event, m)
			}
			return args[0], nil
		}
	}
	return ackResult{}, fmt.Errorf("%s: timed out waiting for ack", event)
}

type config struct {
	base    string
	user    string
	pass    string
	name    string
	target  string
	retries int
	notify  names
}

func loadConfig() (config, error) {
	var cfg config
	flag.StringVar(&cfg.base, "kuma", envOr("KUMA_BASE_URL", "http://192.168.1.201"), "Uptime Kuma base URL")
	flag.StringVar(&cfg.user, "user", envOr("KUMA_USER", "root"), "Uptime Kuma username")
	flag.StringVar(&cfg.name, "name", "", "monitor name (default: the URL)")
	flag.IntVar(&cfg.retries, "retries", 1, "retries before the monitor is marked down")
	flag.Var(&cfg.notify, "notify", "notification name to attach, repeatable (default \"Discord Alert\"; Default enabled notifications are always attached)")
	flag.Parse()

	if len(cfg.notify) == 0 {
		cfg.notify = names{"Discord Alert"}
	}
	if flag.NArg() != 1 {
		return cfg, errors.New("usage: kuma-add-monitor [-name NAME] [-retries N] [-notify NAME]... URL")
	}
	cfg.target = flag.Arg(0)
	if u, err := url.Parse(cfg.target); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return cfg, fmt.Errorf("not an http(s) URL: %q", cfg.target)
	}
	if cfg.name == "" {
		cfg.name = cfg.target
	}
	cfg.pass = os.Getenv("KUMA_PASSWORD")
	if cfg.pass == "" {
		return cfg, errors.New("KUMA_PASSWORD is required (the login password, not a /metrics API key)")
	}
	return cfg, nil
}

func (k *kuma) login(user, pass string) error {
	res, err := k.call("login", map[string]any{"username": user, "password": pass, "token": ""})
	if err != nil {
		return err
	}
	if res.TokenRequired {
		return errors.New("login: account has 2FA enabled, which is not supported")
	}
	if !res.OK {
		return fmt.Errorf("login: %s", res.Msg)
	}
	return nil
}

func (k *kuma) notifications(want []string) (map[string]bool, error) {
	raw, err := k.waitEvent("notificationList")
	if err != nil {
		return nil, err
	}
	return notificationIDs(raw, want)
}

func (k *kuma) addMonitor(monitor map[string]any) (int, error) {
	res, err := k.call("add", monitor)
	if err != nil {
		return 0, err
	}
	if !res.OK {
		return 0, fmt.Errorf("add: %s", res.Msg)
	}
	return res.MonitorID, nil
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	k, err := dial(cfg.base)
	if err != nil {
		return err
	}
	defer k.post("1")

	if err := k.login(cfg.user, cfg.pass); err != nil {
		return err
	}
	ids, err := k.notifications(cfg.notify)
	if err != nil {
		return err
	}
	id, err := k.addMonitor(httpMonitor(cfg.name, cfg.target, cfg.retries, ids))
	if err != nil {
		return err
	}
	fmt.Println(id)
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "kuma-add-monitor:", err)
		os.Exit(1)
	}
}
