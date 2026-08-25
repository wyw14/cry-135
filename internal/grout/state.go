package grout

import (
	"sync"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

type Batch struct {
	ID         string    `json:"id"`
	RingID     string    `json:"ring_id"`
	Generation int64     `json:"generation"`
	TargetM3   float64   `json:"target_m3"`
	PumpedM3   float64   `json:"pumped_m3"`
	Pressure   float64   `json:"pressure_bar"`
	Status     string    `json:"status"`
	Durable    bool      `json:"durable"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type State struct {
	mu      sync.RWMutex
	batches map[string]Batch
}

func NewState() *State {
	return &State{batches: map[string]Batch{}}
}

func (s *State) Set(value Batch) Batch {
	s.mu.Lock()
	defer s.mu.Unlock()
	value.UpdatedAt = time.Now().UTC()
	s.batches[value.RingID] = value
	return value
}

func (s *State) Get(ringID string) (Batch, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.batches[ringID]
	return value, ok
}

func (s *State) All() []Batch {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]Batch, 0, len(s.batches))
	for _, value := range s.batches {
		values = append(values, value)
	}
	return values
}

func (s *State) Equipment(ringID string) model.EquipmentState {
	value, ok := s.Get(ringID)
	return model.EquipmentState{Name: "synchronous-grout", RingID: ringID, Generation: value.Generation, Mode: value.Status, Running: ok && value.Status == "pumping", Healthy: !ok || value.Pressure >= 0, Message: "grout batch tracked", UpdatedAt: value.UpdatedAt}
}
