package conveyor

import (
	"errors"

	"github.com/wyw14/cry-135/internal/model"
)

type Controller struct {
	state *State
}

func NewController(state *State) *Controller {
	return &Controller{state: state}
}

func (c *Controller) Start(ringValue model.Ring, rpm float64) (Snapshot, error) {
	if ringValue.ID == "" || ringValue.Stroke <= 0 || rpm <= 0 {
		return Snapshot{}, errors.New("invalid conveyor start request")
	}
	current := c.state.Current()
	if current.Running {
		return Snapshot{}, errors.New("conveyor is already running")
	}
	return c.state.Set(Snapshot{RingID: ringValue.ID, Generation: ringValue.Stroke, Status: "running", Running: true, RPM: rpm}), nil
}

func (c *Controller) Stop(ringValue model.Ring) (Snapshot, error) {
	current := c.state.Current()
	if current.RingID != ringValue.ID || current.Generation != ringValue.Stroke {
		return Snapshot{}, errors.New("conveyor stop fence mismatch")
	}
	if current.Fault != "" {
		return c.state.Set(Snapshot{RingID: ringValue.ID, Generation: ringValue.Stroke, Status: "stop-failed", Fault: current.Fault, Running: true, RPM: current.RPM}), errors.New(current.Fault)
	}
	return c.state.Set(Snapshot{RingID: ringValue.ID, Generation: ringValue.Stroke, Status: "stopped"}), nil
}

func (c *Controller) Fail(ringValue model.Ring, fault string) Snapshot {
	current := c.state.Current()
	return c.state.Set(Snapshot{RingID: ringValue.ID, Generation: ringValue.Stroke, Status: "fault", Running: current.Running, RPM: current.RPM, Fault: fault})
}

func (c *Controller) Reset(ringValue model.Ring) Snapshot {
	return c.state.Set(Snapshot{RingID: ringValue.ID, Generation: ringValue.Stroke, Status: "ready"})
}

func (c *Controller) Equipment() model.EquipmentState {
	return c.state.Equipment()
}
