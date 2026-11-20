package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
	"gopkg.in/yaml.v3"
)

type configBackend struct {
	Path           string `yaml:"path"`
	Backend        string `yaml:"backend"`
	Host           string `yaml:"host"`
	Port           string `yaml:"port"`
	User           string `yaml:"user"`
	KeyPath        string `yaml:"key_path"`
	WhitelistedVMs []int  `yaml:"whitelisted_vms"`
}

type config struct {
	ListenPort string          `yaml:"listen_port"`
	Backends   []configBackend `yaml:"backends"`
}

type vmSummary struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func loadConfig() config {
	var cfg config

	data, err := os.ReadFile("vm-restart-service.yaml")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("load config: %v", err)
	}
	return cfg
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func sshClient(cfg configBackend) (*ssh.Client, error) {
	var auth ssh.AuthMethod
	key, err := os.ReadFile(cfg.KeyPath)
	if err != nil {
		return nil, err
	}
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, err
	}
	auth = ssh.PublicKeys(signer)

	clientConfig := &ssh.ClientConfig{
		User:            cfg.User,
		Auth:            []ssh.AuthMethod{auth},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         3 * time.Minute,
	}
	return ssh.Dial("tcp", cfg.Host+":"+cfg.Port, clientConfig)
}

func runSSH(cfg configBackend, cmd string) (string, error) {
	client, err := sshClient(cfg)
	if err != nil {
		return "", err
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()

	out, _ := session.CombinedOutput(cmd)
	return string(out), nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func getCommandForBackend(cfg configBackend, id string) string {
	if cfg.Backend == "proxmox" {
		return "qm reboot " + id
	} else {
		return "midclt call vm.stop " + id + " '{\"force\": true}'; sleep 120; midclt call vm.start " + id
	}
}

func listVMs(w http.ResponseWriter, r *http.Request, cfg configBackend) {
	var cmd string
	switch cfg.Backend {
	case "proxmox":
		cmd = "qm list"
	default:
		cmd = "midclt call vm.query"
	}
	out, err := runSSH(cfg, cmd)
	if err != nil {
		log.Printf("list vms (%s) failed: %v", cfg.Backend, err)
		writeErr(w, http.StatusInternalServerError, "list vms: "+err.Error())
		return
	}
	vms, err := parseVMs(cfg.Backend, out)
	if err != nil {
		log.Printf("list vms (%s) parse failed: %v", cfg.Backend, err)
		writeErr(w, http.StatusInternalServerError, "list vms: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, vms)
}

func parseVMs(backend, out string) ([]vmSummary, error) {
	switch backend {
	case "proxmox":
		var vms []vmSummary
		for _, line := range strings.Split(out, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "VMID") {
				continue
			}
			f := strings.Fields(line)
			if len(f) < 2 {
				continue
			}
			id, err := strconv.Atoi(f[0])
			if err != nil {
				continue
			}
			vms = append(vms, vmSummary{ID: id, Name: f[1]})
		}
		return vms, nil
	default:
		var vms []vmSummary
		if err := json.Unmarshal([]byte(out), &vms); err != nil {
			return nil, err
		}
		return vms, nil
	}
}

func rebootVM(w http.ResponseWriter, r *http.Request, cfg configBackend) {
	id := r.PathValue("id")
	if id == "" {
		writeErr(w, http.StatusBadRequest, "missing vm id")
		return
	}
	idNum, err := strconv.Atoi(id)
	if err != nil {
		log.Printf("invalid vm id %q: %v", id, err)
		writeErr(w, http.StatusBadRequest, "vm is not a number")
		return
	}
	if !slices.Contains(cfg.WhitelistedVMs, idNum) {
		writeErr(w, http.StatusBadRequest, "vm is not in whitelist")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{
		"status": "restarting",
		"vm":     id,
	})
	cmd := getCommandForBackend(cfg, id)
	log.Printf("restart vm %s: stop+start (%s)", id, cmd)
	out, err := runSSH(cfg, cmd)
	if err != nil {
		log.Printf("restart vm %s failed: %v (out: %s)", id, err, strings.TrimSpace(out))
		return
	}
	log.Printf("restart vm %s done: %s", id, strings.TrimSpace(out))
}

func main() {
	cfg := loadConfig()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	for _, backend := range cfg.Backends {
		mux.HandleFunc("GET "+backend.Path, func(w http.ResponseWriter, r *http.Request) {
			listVMs(w, r, backend)
		})
		mux.HandleFunc("POST "+backend.Path+"/{id}/restart", func(w http.ResponseWriter, r *http.Request) {
			rebootVM(w, r, backend)
		})
	}

	log.Printf("vm-restart-service listening on %s", cfg.ListenPort)
	if err := http.ListenAndServe(cfg.ListenPort, mux); err != nil {
		log.Fatal(err)
	}
}
