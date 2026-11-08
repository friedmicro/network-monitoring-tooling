package main

import (
	"context"
	"sync"
	"time"
)

type haStatus struct {
	Computed struct {
		Flags struct {
			BaseStationServiceOffline bool `json:"base_station_service_offline"`
		} `json:"flags"`
	} `json:"computed"`
}

type config struct {
	pollInterval       time.Duration
	downThreshold      time.Duration
	restartCooldown    time.Duration
	apiURL             string
	listenAddr         string
	probeTimeout       time.Duration
	restartHTTPTimeout time.Duration
	haUrl              string
}

type monitor struct {
	cfg    config
	vms    []VM
	states map[int]*vmState
}

type VM struct {
	ID      int
	Name    string
	Probe   func(ctx context.Context) error
	Backend string
}

type vmState struct {
	mu            sync.Mutex
	downSince     time.Time
	restartFired  time.Time
	restartCount  int
	consecutiveUp int
	lastProbeErr  error
	lastProbeTime time.Time
}
