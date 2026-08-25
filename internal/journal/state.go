package journal

import (
	"encoding/json"
	"sync"
	"time"
)

type Event struct {
	ID         string          `json:"id"`
	Sequence   int64           `json:"sequence"`
	Kind       string          `json:"kind"`
	RingID     string          `json:"ring_id"`
	Payload    json.RawMessage `json:"payload"`
	RecordedAt time.Time       `json:"recorded_at"`
}

type Snapshot struct {
	Sequence int64           `json:"sequence"`
	State    json.RawMessage `json:"state"`
	SavedAt  time.Time       `json:"saved_at"`
}

type State struct {
	mu       sync.RWMutex
	events   []Event
	snapshot Snapshot
}

func NewState() *State {
	return &State{}
}

func (s *State) Append(value Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, value)
}

func (s *State) Events(after int64) []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]Event, 0)
	for _, event := range s.events {
		if event.Sequence > after {
			copyEvent := event
			copyEvent.Payload = append(json.RawMessage(nil), event.Payload...)
			values = append(values, copyEvent)
		}
	}
	return values
}

func (s *State) LastSequence() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.events) == 0 {
		return s.snapshot.Sequence
	}
	return s.events[len(s.events)-1].Sequence
}

func (s *State) SetSnapshot(value Snapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value.State = append(json.RawMessage(nil), value.State...)
	s.snapshot = value
}

func (s *State) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value := s.snapshot
	value.State = append(json.RawMessage(nil), value.State...)
	return value
}

func (s *State) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.events)
}
