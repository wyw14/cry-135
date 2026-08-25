package pressure

import (
	"sync"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

type State struct {
	mu      sync.RWMutex
	samples []model.PressureSample
	online  map[string]bool
}

func NewState() *State {
	return &State{online: map[string]bool{}}
}

func (s *State) Add(sample model.PressureSample) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.samples = append(s.samples, sample)
	s.online[sample.SourceID] = true
}

func (s *State) SetOnline(sourceID string, online bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.online[sourceID] = online
}

func (s *State) Samples(ringID string) []model.PressureSample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]model.PressureSample, 0, len(s.samples))
	for _, sample := range s.samples {
		if sample.RingID == ringID {
			values = append(values, sample)
		}
	}
	return values
}

func (s *State) OnlineSources() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]string, 0, len(s.online))
	for sourceID, online := range s.online {
		if online {
			values = append(values, sourceID)
		}
	}
	return values
}

func (s *State) Latest(ringID string) (model.PressureSample, bool) {
	values := s.Samples(ringID)
	if len(values) == 0 {
		return model.PressureSample{}, false
	}
	latest := values[0]
	for _, value := range values[1:] {
		if value.ObservedAt.After(latest.ObservedAt) {
			latest = value
		}
	}
	return latest, true
}

func (s *State) Equipment(ringID string) model.EquipmentState {
	latest, ok := s.Latest(ringID)
	return model.EquipmentState{Name: "face-pressure", RingID: ringID, Mode: latest.Kind, Running: ok, Healthy: len(s.OnlineSources()) >= 2, Message: "pressure telemetry available", UpdatedAt: latest.ObservedAt}
}

func (s *State) Prune(before time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.samples[:0]
	for _, sample := range s.samples {
		if !sample.ObservedAt.Before(before) {
			kept = append(kept, sample)
		}
	}
	removed := len(s.samples) - len(kept)
	s.samples = kept
	return removed
}
