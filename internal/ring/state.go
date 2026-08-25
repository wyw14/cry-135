package ring

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

type State struct {
	mu         sync.RWMutex
	current    model.Ring
	operations []model.Operation
}

func NewState() *State {
	now := time.Now().UTC()
	return &State{current: model.Ring{Phase: model.RingComplete, UpdatedAt: now}}
}

func (s *State) Current() model.Ring {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

func (s *State) Replace(value model.Ring) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value.UpdatedAt = time.Now().UTC()
	s.current = value
}

func (s *State) Update(fn func(*model.Ring) error) (model.Ring, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.current
	if err := fn(&next); err != nil {
		return s.current, err
	}
	next.UpdatedAt = time.Now().UTC()
	s.current = next
	return next, nil
}

func (s *State) Transition(expected model.RingPhase, next model.RingPhase) (model.Ring, error) {
	return s.Update(func(value *model.Ring) error {
		if value.Phase != expected {
			return errors.New("ring phase transition rejected")
		}
		value.Phase = next
		value.CommandEpoch++
		return nil
	})
}

func (s *State) AddOperation(value model.Operation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.operations = append(s.operations, value)
}

func (s *State) FinishOperation(id, status, summary string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for index := range s.operations {
		if s.operations[index].ID != id {
			continue
		}
		s.operations[index].Status = status
		s.operations[index].Summary = summary
		s.operations[index].UpdatedAt = time.Now().UTC()
		return true
	}
	return false
}

func (s *State) Operations() []model.Operation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return model.CopyOperations(s.operations)
}
