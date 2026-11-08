package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func newMonitor(cfg config) *monitor {
	vms := registry()
	states := make(map[int]*vmState, len(vms))
	for _, v := range vms {
		states[v.ID] = &vmState{}
	}
	return &monitor{cfg: cfg, vms: vms, states: states}
}

func (m *monitor) run(ctx context.Context) {
	log.Printf("watchdog: monitoring %d VM(s) every %s (down threshold %s, restart cooldown %s)",
		len(m.vms), m.cfg.pollInterval, m.cfg.downThreshold, m.cfg.restartCooldown)
	ticker := time.NewTicker(m.cfg.pollInterval)
	defer ticker.Stop()
	m.poll(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			m.pollAt(ctx, now)
		}
	}
}

func (m *monitor) poll(ctx context.Context) {
	m.pollAt(ctx, time.Now())
}

func (m *monitor) pollAt(ctx context.Context, now time.Time) {
	for _, vm := range m.vms {
		st := m.states[vm.ID]
		probeCtx, cancel := context.WithTimeout(ctx, m.cfg.probeTimeout)
		err := vm.Probe(probeCtx)
		cancel()

		up := err == nil
		st.recordProbe(now, up, err)

		if up {
			if st.consecutiveUp == 1 {
				log.Printf("vm %d (%s): up", vm.ID, vm.Name)
			}
			continue
		}

		down, dur := st.isDown(now)
		if !down {
			continue
		}
		log.Printf("vm %d (%s): DOWN for %s (probe: %v)", vm.ID, vm.Name, dur.Round(time.Second), err)
		if !st.canFire(now, m.cfg.downThreshold, m.cfg.restartCooldown) {
			continue
		}
		if err := restartVM(ctx, vm, m.cfg); err != nil {
			log.Printf("vm %d (%s): restart FAILED: %v", vm.ID, vm.Name, err)
			continue
		}
		st.markRestartFired(now)
		log.Printf("vm %d (%s): issued restart (%d total)", vm.ID, vm.Name, st.restartCount)
	}
}

func main() {
	cfg := loadConfig()
	mon := newMonitor(cfg)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	mon.run(ctx)
}
