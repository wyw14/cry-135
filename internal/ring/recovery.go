package ring

import (
	"errors"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

type Snapshot struct {
	Ring       model.Ring        `json:"ring"`
	Operations []model.Operation `json:"operations"`
	SavedAt    time.Time         `json:"saved_at"`
}

func (s *State) Snapshot() Snapshot {
	return Snapshot{
		Ring:       s.Current(),
		Operations: s.Operations(),
		SavedAt:    time.Now().UTC(),
	}
}

func ValidateSnapshot(snapshot Snapshot) error {
	if snapshot.Ring.ID == "" && snapshot.Ring.Number != 0 {
		return errors.New("ring identity is missing")
	}
	if snapshot.Ring.ID != "" && snapshot.Ring.Owner == "" {
		return errors.New("ring owner fence is missing")
	}
	if snapshot.Ring.Stroke < 0 || snapshot.Ring.CommandEpoch < 0 {
		return errors.New("ring generation cannot be negative")
	}
	for _, operation := range snapshot.Operations {
		if operation.ID == "" || operation.RingID == "" {
			return errors.New("operation identity is incomplete")
		}
	}
	return nil
}

func (s *State) Fence() (string, int64, int64) {
	value := s.Current()
	return value.Owner, value.Stroke, value.CommandEpoch
}

func (s *State) Accepts(owner string, stroke, epoch int64) bool {
	currentOwner, currentStroke, currentEpoch := s.Fence()
	return owner == currentOwner && stroke == currentStroke && epoch == currentEpoch
}
