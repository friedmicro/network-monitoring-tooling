package main

import (
	"time"
)

func (s *vmState) recordProbe(now time.Time, ok bool, probeErr error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastProbeTime = now
	s.lastProbeErr = probeErr
	if ok {
		s.downSince = time.Time{}
		s.consecutiveUp++
		return
	}
	s.consecutiveUp = 0
	if s.downSince.IsZero() {
		s.downSince = now
	}
}

func (s *vmState) isDown(now time.Time) (bool, time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.downSince.IsZero() {
		return false, 0
	}
	return true, now.Sub(s.downSince)
}

func (s *vmState) markRestartFired(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.restartFired = now
	s.restartCount++
	s.downSince = now
}

func (s *vmState) canFire(now time.Time, threshold, cooldown time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.downSince.IsZero() {
		return false
	}
	if now.Sub(s.downSince) < threshold {
		return false
	}
	if !s.restartFired.IsZero() && now.Sub(s.restartFired) < cooldown {
		return false
	}
	return true
}
