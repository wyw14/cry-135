package cutter

import (
	"sync"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

type Snapshot struct {
	RingID     string    `json:"ring_id"`
	Generation int64     `json:"generation"`
	CommandID  string    `json:"command_id"`
	RPM        float64   `json:"rpm"`
	TorqueKNM  float64   `json:"torque_knm"`
	Status     string    `json:"status"`
	Fault      string    `json:"fault"`
	ObservedAt time.Time `json:"observed_at"`
}

type State struct {
	mu      sync.RWMutex
	current Snapshot
	history []Snapshot
}

func NewState() *State {
	return &State{}
}

func (s *State) Set(value Snapshot) Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	value.ObservedAt = time.Now().UTC()
	s.current = value
	s.history = append(s.history, value)
	return value
}

func (s *State) Current() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

func (s *State) History() []Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]Snapshot, len(s.history))
	copy(values, s.history)
	return values
}

func (s *State) Equipment() model.EquipmentState {
	value := s.Current()
	return model.EquipmentState{Name: "cutter-head", RingID: value.RingID, Generation: value.Generation, Mode: value.Status, Running: value.RPM > 0, Healthy: value.Fault == "", Message: value.Fault, UpdatedAt: value.ObservedAt}
}

func (s *State) Faults(ringID string) []Snapshot {
	values := make([]Snapshot, 0)
	for _, value := range s.History() {
		if value.RingID == ringID && value.Fault != "" {
			values = append(values, value)
		}
	}
	return values
}
