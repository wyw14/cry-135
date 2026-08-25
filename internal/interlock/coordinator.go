package interlock

import (
	"errors"

	"github.com/wyw14/cry-135/internal/model"
)

type DurableWriter interface {
	Append(kind, ringID string, payload any) (string, error)
}

type Coordinator struct {
	state  *State
	writer DurableWriter
}

func NewCoordinator(state *State, writer DurableWriter) *Coordinator {
	return &Coordinator{state: state, writer: writer}
}

func (c *Coordinator) Record(permit model.Permit) error {
	if permit.ID == "" || permit.RingID == "" || permit.Kind == "" {
		return errors.New("permit identity is incomplete")
	}
	if _, err := c.writer.Append("interlock-permit", permit.RingID, permit); err != nil {
		return err
	}
	c.state.Record(permit)
	return nil
}

func (c *Coordinator) EvaluatePressure(ringID string, samples []model.PressureSample, stable bool, requiredSources int) (model.Permit, error) {
	permit := PressurePermit(ringID, samples, stable, requiredSources)
	if err := c.Record(permit); err != nil {
		return model.Permit{}, err
	}
	return permit, nil
}

func (c *Coordinator) EvaluateAdvance(ringValue model.Ring, cutter model.EquipmentState, conveyor model.EquipmentState, pressure model.Permit) (model.Permit, error) {
	permit := AdvancePermit(ringValue, cutter, conveyor, pressure)
	if err := c.Record(permit); err != nil {
		return model.Permit{}, err
	}
	return permit, nil
}

func (c *Coordinator) Require(ringID, kind string) (model.Permit, error) {
	permit, ok := c.state.Latest(ringID, kind)
	if !ok {
		return model.Permit{}, errors.New("permit has not been evaluated")
	}
	return permit, RequireGranted(permit)
}

func (c *Coordinator) Permits(ringID string) []model.Permit {
	return c.state.Permits(ringID)
}

func (c *Coordinator) Equipment(ringID string) model.EquipmentState {
	return c.state.Equipment(ringID)
}
