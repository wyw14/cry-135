package advance

import (
	"context"
	"errors"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

type RingFence interface {
	Current() model.Ring
}

type Coordinator struct {
	state      *State
	controller *Controller
	rings      RingFence
}

func NewCoordinator(state *State, controller *Controller, rings RingFence) *Coordinator {
	return &Coordinator{state: state, controller: controller, rings: rings}
}

func (c *Coordinator) Ramp(ctx context.Context, target float64) error {
	ringValue := c.rings.Current()
	if ringValue.ID == "" || ringValue.Phase != model.RingExcavating {
		return errors.New("ring is not excavating")
	}
	return c.controller.Start(ctx, ringValue.ID, ringValue.Stroke, target)
}

func (c *Coordinator) Suspend() Sample {
	c.controller.Suspend()
	current := c.rings.Current()
	value := c.state.Current()
	if value.RingID != current.ID || value.Generation != current.Stroke {
		return c.state.Reset(current.ID, current.Stroke)
	}
	return c.state.Set(value.RingID, value.Generation, value.ThrustKN, false)
}

func (c *Coordinator) AwaitAtLeast(target float64, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		value := c.state.Current()
		if value.ThrustKN >= target {
			return true
		}
		time.Sleep(2 * time.Millisecond)
	}
	return false
}

func (c *Coordinator) Snapshot() Sample {
	return c.state.Current()
}

func (c *Coordinator) Equipment() model.EquipmentState {
	return c.state.Equipment()
}

func (c *Coordinator) Peak() float64 {
	return c.state.Peak(c.rings.Current().ID)
}
