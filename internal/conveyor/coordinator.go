package conveyor

import (
	"errors"

	"github.com/wyw14/cry-135/internal/model"
)

type Coordinator struct {
	controller *Controller
}

func NewCoordinator(controller *Controller) *Coordinator {
	return &Coordinator{controller: controller}
}

func (c *Coordinator) Start(ringValue model.Ring, rpm float64) (Snapshot, error) {
	if ringValue.Phase != model.RingExcavating {
		return Snapshot{}, errors.New("ring is not excavating")
	}
	return c.controller.Start(ringValue, rpm)
}

func (c *Coordinator) Stop(ringValue model.Ring) (Snapshot, error) {
	return c.controller.Stop(ringValue)
}

func (c *Coordinator) Fail(ringValue model.Ring, fault string) Snapshot {
	return c.controller.Fail(ringValue, fault)
}

func (c *Coordinator) AssemblyReadiness(ringValue model.Ring, cutter model.EquipmentState) error {
	conveyor := c.controller.state.Current()
	if conveyor.RingID != ringValue.ID || conveyor.Generation != ringValue.Stroke {
		return errors.New("conveyor state fence mismatch")
	}
	if conveyor.Fault != "" {
		return errors.New(conveyor.Fault)
	}
	if conveyor.Running || conveyor.Status != "stopped" {
		return errors.New("conveyor has not stopped")
	}
	if !cutter.Healthy {
		return errors.New(cutter.Message)
	}
	if cutter.Running || cutter.Mode != "stopped" {
		return errors.New("cutter has not stopped")
	}
	return nil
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
