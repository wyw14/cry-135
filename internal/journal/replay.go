package journal

import (
	"encoding/json"
	"errors"
)

type Handler func(Event) error

type Replay struct {
	store *Store
}

func NewReplay(store *Store) *Replay {
	return &Replay{store: store}
}

func (r *Replay) Run(after int64, handlers map[string]Handler) (int64, error) {
	sequence := after
	for _, event := range r.store.state.Events(after) {
		handler, ok := handlers[event.Kind]
		if !ok {
			sequence = event.Sequence
			continue
		}
		if err := handler(event); err != nil {
			return sequence, err
		}
		sequence = event.Sequence
	}
	return sequence, nil
}

func Decode[T any](event Event) (T, error) {
	var value T
	if len(event.Payload) == 0 {
		return value, errors.New("event payload is empty")
	}
	if err := json.Unmarshal(event.Payload, &value); err != nil {
		return value, err
	}
	return value, nil
}

func (r *Replay) Count(after int64) int {
	return len(r.store.state.Events(after))
}

func (r *Replay) Latest(kind, ringID string) (Event, bool) {
	events := r.store.state.Events(0)
	for index := len(events) - 1; index >= 0; index-- {
		if events[index].Kind == kind && events[index].RingID == ringID {
			return events[index], true
		}
	}
	return Event{}, false
}
