package main

import (
	"context"
	"fmt"
)

func registry() []VM {
	return []VM{
		lowTrust(),
		ha(),
	}
}

func lowTrust() VM {
	return VM{
		ID:   12,
		Name: "Low_Trust",
		Probe: func(ctx context.Context) error {
			addr := env("LOW_TRUST_PROBE_ADDR", "192.168.1.74:8096")
			if err := tcpProbe(ctx, addr); err != nil {
				return fmt.Errorf("jellyfin probe %s: %w", addr, err)
			}
			return nil
		},
		Backend: "truenas",
	}
}

func ha() VM {
	return VM{
		ID:   105,
		Name: "HA",
		Probe: func(ctx context.Context) error {
			if err := haProbe(ctx); err != nil {
				return fmt.Errorf("home assistant probe: %w", err)
			}
			return nil
		},
		Backend: "proxmox",
	}
}
