package pressure

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-135/internal/model"
)

type Coordinator struct {
	state *State
}

func NewCoordinator(state *State) *Coordinator {
	return &Coordinator{state: state}
}

func (c *Coordinator) Observe(ringID, sourceID, kind, revision string, value float64, observedAt time.Time) (model.PressureSample, error) {
	if ringID == "" || sourceID == "" || revision == "" {
		return model.PressureSample{}, errors.New("pressure identity is incomplete")
	}
	if observedAt.IsZero() {
		observedAt = time.Now().UTC()
	}
	sample := model.PressureSample{ID: uuid.NewString(), RingID: ringID, SourceID: sourceID, Kind: kind, ValueBar: value, Revision: revision, ObservedAt: observedAt}
	c.state.Add(sample)
	return sample, nil
}

func (c *Coordinator) Stable(ringID string, minimum, maximum float64, dwell, maximumGap time.Duration) (WindowResult, error) {
	return EvaluateWindow(c.state.Samples(ringID), minimum, maximum, dwell, 24*time.Hour)
}

func (c *Coordinator) IndependentSourceCount(ringID string) int {
	return len(IndependentSources(c.state.Samples(ringID)))
}

func (c *Coordinator) SetSourceOnline(sourceID string, online bool) {
	c.state.SetOnline(sourceID, online)
}

func (c *Coordinator) Equipment(ringID string) model.EquipmentState {
	return c.state.Equipment(ringID)
}

func (c *Coordinator) Latest(ringID string) (model.PressureSample, bool) {
	return c.state.Latest(ringID)
}

func (c *Coordinator) Prune(before time.Time) int {
	return c.state.Prune(before)
}
