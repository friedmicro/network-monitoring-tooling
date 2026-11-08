package main

import (
	"os"
	"time"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envDur(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func loadConfig() config {
	return config{
		pollInterval:       envDur("WATCHDOG_POLL_INTERVAL", 30*time.Second),
		downThreshold:      envDur("WATCHDOG_DOWN_THRESHOLD", 5*time.Minute),
		restartCooldown:    envDur("WATCHDOG_RESTART_COOLDOWN", 10*time.Minute),
		apiURL:             env("VM_API_URL", "http://192.168.1.75:8080"),
		listenAddr:         env("WATCHDOG_LISTEN", ":9090"),
		probeTimeout:       envDur("WATCHDOG_PROBE_TIMEOUT", 5*time.Second),
		restartHTTPTimeout: envDur("WATCHDOG_RESTART_HTTP_TIMEOUT", 3*time.Minute),
		haUrl:              env("HA_URL", "http://api.serpents.friedmicro-lab.org/status"),
	}
}
