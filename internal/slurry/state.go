package slurry

import (
	"sync"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

type Circuit struct {
	RingID            string    `json:"ring_id"`
	SupplyOpen        bool      `json:"supply_open"`
	DischargeOpen     bool      `json:"discharge_open"`
	BypassOpen        bool      `json:"bypass_open"`
	DischargeIsolated bool      `json:"discharge_isolated"`
	FlowM3Minute      float64   `json:"flow_m3_minute"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type State struct {
	mu      sync.RWMutex
	current Circuit
	history []Circuit
}

func NewState() *State {
	return &State{}
}

func (s *State) Update(fn func(*Circuit) error) (Circuit, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.current
	if err := fn(&next); err != nil {
		return s.current, err
	}
	next.UpdatedAt = time.Now().UTC()
	s.current = next
	s.history = append(s.history, next)
	return next, nil
}

func (s *State) Current() Circuit {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

func (s *State) History() []Circuit {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]Circuit, len(s.history))
	copy(values, s.history)
	return values
}

func (s *State) Equipment() model.EquipmentState {
	value := s.Current()
	mode := "isolated"
	if value.BypassOpen {
		mode = "bypass"
	} else if value.DischargeOpen {
		mode = "circulating"
	}
	return model.EquipmentState{Name: "slurry-circuit", RingID: value.RingID, Mode: mode, Running: value.SupplyOpen, Healthy: value.DischargeOpen || value.DischargeIsolated, Message: "slurry route interlocked", UpdatedAt: value.UpdatedAt}
}

func (s *State) PeakFlow() float64 {
	peak := 0.0
	for _, value := range s.History() {
		if value.FlowM3Minute > peak {
			peak = value.FlowM3Minute
		}
	}
	return peak
}
