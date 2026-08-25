package grout

import (
	"errors"
	"math"

	"github.com/google/uuid"
)

type Sequence struct {
	state *State
}

func NewSequence(state *State) *Sequence {
	return &Sequence{state: state}
}

func (s *Sequence) Begin(ringID string, generation int64, target float64) (Batch, error) {
	if ringID == "" || generation <= 0 || target <= 0 || math.IsNaN(target) {
		return Batch{}, errors.New("invalid grout batch")
	}
	if current, ok := s.state.Get(ringID); ok && current.Status != "complete" {
		return Batch{}, errors.New("grout batch is already active")
	}
	return s.state.Set(Batch{ID: uuid.NewString(), RingID: ringID, Generation: generation, TargetM3: target, Status: "pumping"}), nil
}

func (s *Sequence) Pump(ringID string, generation int64, volume, pressure float64) (Batch, error) {
	value, ok := s.state.Get(ringID)
	if !ok || value.Generation != generation || value.Status != "pumping" {
		return Batch{}, errors.New("grout batch fence mismatch")
	}
	if volume <= 0 || pressure <= 0 {
		return Batch{}, errors.New("invalid grout pump measurement")
	}
	value.PumpedM3 += volume
	value.Pressure = pressure
	if value.PumpedM3 >= value.TargetM3 {
		value.Status = "filled"
	}
	return s.state.Set(value), nil
}

func (s *Sequence) Seal(ringID string, generation int64) (Batch, error) {
	value, ok := s.state.Get(ringID)
	if !ok || value.Generation != generation || value.Status != "filled" {
		return Batch{}, errors.New("grout batch is not filled")
	}
	value.Status = "complete"
	value.Durable = true
	return s.state.Set(value), nil
}

func (s *Sequence) Complete(ringID string, generation int64) bool {
	value, ok := s.state.Get(ringID)
	return ok && value.Generation == generation && value.Status == "complete" && value.Durable
}

func (s *Sequence) Equipment(ringID string) interface{} {
	return s.state.Equipment(ringID)
}
