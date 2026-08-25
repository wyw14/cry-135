package cutter

import (
	"errors"

	"github.com/wyw14/cry-135/internal/model"
)

type Coordinator struct {
	controller *Controller
	proofs     *StopProofs
}

func NewCoordinator(controller *Controller, proofs *StopProofs) *Coordinator {
	return &Coordinator{controller: controller, proofs: proofs}
}

func (c *Coordinator) Start(ringValue model.Ring, rpm, torque float64) (Snapshot, error) {
	command := model.NewCommand("cutter-start", ringValue.ID, ringValue.Stroke, ringValue.CommandEpoch)
	return c.controller.Start(command, rpm, torque)
}

func (c *Coordinator) Stop(ringValue model.Ring) (model.Command, Snapshot, error) {
	command := model.NewCommand("cutter-stop", ringValue.ID, ringValue.Stroke, ringValue.CommandEpoch)
	value, ack, err := c.controller.Stop(command)
	if err != nil {
		return model.Command{}, Snapshot{}, err
	}
	if err := c.proofs.Record(ack); err != nil {
		return model.Command{}, Snapshot{}, err
	}
	return command, value, nil
}

func (c *Coordinator) RequireStopped(command model.Command) error {
	if !c.proofs.Confirmed(command) {
		return errors.New("current cutter stop command has no zero speed proof")
	}
	return nil
}

func (c *Coordinator) Trip(ringValue model.Ring, fault string) Snapshot {
	command := model.NewCommand("cutter-trip", ringValue.ID, ringValue.Stroke, ringValue.CommandEpoch)
	return c.controller.Trip(command, fault)
}

func (c *Coordinator) Snapshot() Snapshot {
	return c.controller.state.Current()
}

func (c *Coordinator) Equipment() model.EquipmentState {
	return c.controller.Equipment()
}

func (c *Coordinator) Faults(ringID string) []Snapshot {
	return c.controller.state.Faults(ringID)
}
