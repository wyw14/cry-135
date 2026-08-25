package cutter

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

func (c *Controller) Start(command model.Command, rpm, torque float64) (Snapshot, error) {
	if command.RingID == "" || command.ID == "" || command.Generation <= 0 || rpm <= 0 {
		return Snapshot{}, errors.New("invalid cutter start command")
	}
	current := c.state.Current()
	if current.RPM > 0 {
		return Snapshot{}, errors.New("cutter is already rotating")
	}
	return c.state.Set(Snapshot{RingID: command.RingID, Generation: command.Generation, CommandID: command.ID, RPM: rpm, TorqueKNM: torque, Status: "running"}), nil
}

func (c *Controller) Stop(command model.Command) (Snapshot, model.Acknowledgement, error) {
	current := c.state.Current()
	if command.RingID != current.RingID || command.Generation != current.Generation {
		return Snapshot{}, model.Acknowledgement{}, errors.New("cutter stop command fence mismatch")
	}
	value := c.state.Set(Snapshot{RingID: command.RingID, Generation: command.Generation, CommandID: command.ID, Status: "stopped"})
	ack := model.NewAcknowledgement(command, 0, "zero-speed", "cutter rotation reached zero")
	return value, ack, nil
}

func (c *Controller) Trip(command model.Command, fault string) Snapshot {
	current := c.state.Current()
	return c.state.Set(Snapshot{RingID: command.RingID, Generation: command.Generation, CommandID: command.ID, RPM: 0, TorqueKNM: current.TorqueKNM, Status: "tripped", Fault: fault})
}

func (c *Controller) Reset(command model.Command) (Snapshot, error) {
	current := c.state.Current()
	if current.RingID != command.RingID || current.Generation != command.Generation {
		return Snapshot{}, errors.New("cutter reset fence mismatch")
	}
	return c.state.Set(Snapshot{RingID: command.RingID, Generation: command.Generation, CommandID: command.ID, Status: "ready"}), nil
}

func (c *Controller) Equipment() model.EquipmentState {
	return c.state.Equipment()
}
