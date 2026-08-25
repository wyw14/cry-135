package survey

import (
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

type Measurement struct {
	ID         string    `json:"id"`
	RingID     string    `json:"ring_id"`
	Revision   string    `json:"revision"`
	Station    string    `json:"station"`
	Horizontal float64   `json:"horizontal_mm"`
	Vertical   float64   `json:"vertical_mm"`
	Roll       float64   `json:"roll_mrad"`
	ObservedAt time.Time `json:"observed_at"`
}

type State struct {
	mu           sync.RWMutex
	measurements map[string][]Measurement
	revisions    map[string]string
}

func NewState() *State {
	return &State{measurements: map[string][]Measurement{}, revisions: map[string]string{}}
}

func (s *State) SetRevision(ringID, revision string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revisions[ringID] = revision
}

func (s *State) Revision(ringID string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.revisions[ringID]
}

func (s *State) Add(value Measurement) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.measurements[value.RingID] = append(s.measurements[value.RingID], value)
}

func (s *State) Measurements(ringID, revision string) []Measurement {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]Measurement, 0)
	for _, value := range s.measurements[ringID] {
		if value.Revision == revision {
			values = append(values, value)
		}
	}
	sort.Slice(values, func(left, right int) bool { return values[left].ObservedAt.Before(values[right].ObservedAt) })
	return values
}

func (s *State) All(ringID string) []Measurement {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := append([]Measurement(nil), s.measurements[ringID]...)
	return values
}

func (s *State) Equipment(ringID string) model.EquipmentState {
	revision := s.Revision(ringID)
	values := s.Measurements(ringID, revision)
	updated := time.Time{}
	if len(values) > 0 {
		updated = values[len(values)-1].ObservedAt
	}
	return model.EquipmentState{Name: "guidance-survey", RingID: ringID, Mode: revision, Running: len(values) > 0, Healthy: revision != "", Message: "survey revision isolated", UpdatedAt: updated}
}
