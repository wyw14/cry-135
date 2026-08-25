package interlock

import (
	"sync"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

type State struct {
	mu      sync.RWMutex
	permits []model.Permit
	blocked map[string][]string
}

func NewState() *State {
	return &State{blocked: map[string][]string{}}
}

func (s *State) Record(permit model.Permit) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.permits = append(s.permits, permit)
	if permit.Granted {
		delete(s.blocked, permit.RingID+":"+permit.Kind)
	} else {
		s.blocked[permit.RingID+":"+permit.Kind] = model.CopyStrings(permit.Reasons)
	}
}

func (s *State) Permits(ringID string) []model.Permit {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]model.Permit, 0)
	for _, permit := range s.permits {
		if permit.RingID == ringID {
			values = append(values, permit)
		}
	}
	return model.CopyPermits(values)
}

func (s *State) Latest(ringID, kind string) (model.Permit, bool) {
	values := s.Permits(ringID)
	for index := len(values) - 1; index >= 0; index-- {
		if values[index].Kind == kind {
			return values[index], true
		}
	}
	return model.Permit{}, false
}

func (s *State) Blocked(ringID string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]string, 0)
	for key, reasons := range s.blocked {
		if len(key) >= len(ringID)+1 && key[:len(ringID)] == ringID {
			values = append(values, reasons...)
		}
	}
	return values
}

func (s *State) Equipment(ringID string) model.EquipmentState {
	reasons := s.Blocked(ringID)
	message := "all evaluated interlocks granted"
	if len(reasons) > 0 {
		message = reasons[0]
	}
	return model.EquipmentState{Name: "safety-interlocks", RingID: ringID, Mode: "evaluated", Healthy: len(reasons) == 0, Message: message, UpdatedAt: time.Now().UTC()}
}
