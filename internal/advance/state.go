package advance

import (
	"sync"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

type Sample struct {
	RingID     string    `json:"ring_id"`
	Generation int64     `json:"generation"`
	ThrustKN   float64   `json:"thrust_kn"`
	Active     bool      `json:"active"`
	ObservedAt time.Time `json:"observed_at"`
}

type State struct {
	mu      sync.RWMutex
	current Sample
	history []Sample
}

func NewState() *State {
	return &State{}
}

func (s *State) Set(ringID string, generation int64, thrust float64, active bool) Sample {
	s.mu.Lock()
	defer s.mu.Unlock()
	value := Sample{RingID: ringID, Generation: generation, ThrustKN: thrust, Active: active, ObservedAt: time.Now().UTC()}
	s.current = value
	s.history = append(s.history, value)
	return value
}

func (s *State) Current() Sample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

func (s *State) History() []Sample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]Sample, len(s.history))
	copy(values, s.history)
	return values
}

func (s *State) Equipment() model.EquipmentState {
	current := s.Current()
	mode := "idle"
	if current.Active {
		mode = "ramping"
	}
	return model.EquipmentState{
		Name:       "advance-jacks",
		RingID:     current.RingID,
		Generation: current.Generation,
		Mode:       mode,
		Running:    current.Active,
		Healthy:    true,
		Message:    "thrust control synchronized",
		UpdatedAt:  current.ObservedAt,
	}
}

func (s *State) Reset(ringID string, generation int64) Sample {
	return s.Set(ringID, generation, 0, false)
}

func (s *State) Peak(ringID string) float64 {
	peak := 0.0
	for _, value := range s.History() {
		if value.RingID == ringID && value.ThrustKN > peak {
			peak = value.ThrustKN
		}
	}
	return peak
}
