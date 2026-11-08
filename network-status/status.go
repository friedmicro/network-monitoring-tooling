package main

import (
	"fmt"
	"time"
)

type Monitor struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Status      int    `json:"status"`
	StatusLabel string `json:"status_label"`
}

type InferenceNode struct {
	Label          string `json:"label"`
	Model          string `json:"model"`
	Busy           bool   `json:"busy"`
	MemoryPressure string `json:"memory_pressure"`
}

type Snapshot struct {
	GeneratedAt time.Time       `json:"generated_at"`
	Monitors    []Monitor       `json:"monitors"`
	Inference   []InferenceNode `json:"inference"`
}

func (m Monitor) IsDown() bool { return m.Status == 0 }

func LabelFor(status int) string {
	switch status {
	case 1:
		return "UP"
	case 0:
		return "DOWN"
	case 2:
		return "PENDING"
	case 3:
		return "MAINTENANCE"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", status)
	}
}
