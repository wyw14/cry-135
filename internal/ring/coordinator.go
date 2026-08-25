package ring

import (
	"errors"
	"fmt"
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

func (c *Coordinator) Prepare(number int) (model.Ring, model.Operation, error) {
	if number <= 0 {
		return model.Ring{}, model.Operation{}, errors.New("ring number must be positive")
	}
	current := c.state.Current()
	if current.ID != "" && current.Phase != model.RingComplete {
		return model.Ring{}, model.Operation{}, errors.New("current ring is not complete")
	}
	now := time.Now().UTC()
	ringValue := model.Ring{
		ID:             uuid.NewString(),
		Number:         number,
		Phase:          model.RingPrepared,
		Stroke:         current.Stroke + 1,
		CommandEpoch:   current.CommandEpoch + 1,
		Owner:          uuid.NewString(),
		SurveyRevision: uuid.NewString(),
		UpdatedAt:      now,
	}
	operation := model.NewOperation(ringValue.ID, "prepare-ring", ringValue.Stroke)
	c.state.Replace(ringValue)
	c.state.AddOperation(operation)
	return ringValue, operation, nil
}

func (c *Coordinator) StartExcavation() (model.Ring, error) {
	current := c.state.Current()
	if !current.PressurePermit {
		return model.Ring{}, errors.New("face pressure permit is missing")
	}
	return c.state.Transition(model.RingPrepared, model.RingExcavating)
}

func (c *Coordinator) StopExcavation() (model.Ring, error) {
	return c.state.Transition(model.RingExcavating, model.RingStopped)
}

func (c *Coordinator) BeginAssembly() (model.Ring, error) {
	return c.state.Transition(model.RingStopped, model.RingAssembling)
}

func (c *Coordinator) BeginGrouting() (model.Ring, error) {
	current := c.state.Current()
	if !current.SegmentLocked {
		return model.Ring{}, errors.New("current ring segment locks are incomplete")
	}
	return c.state.Transition(model.RingAssembling, model.RingGrouting)
}

func (c *Coordinator) MarkSurveyed() (model.Ring, error) {
	current := c.state.Current()
	if !current.GroutDurable {
		return model.Ring{}, errors.New("durable grout proof is missing")
	}
	return c.state.Transition(model.RingGrouting, model.RingSurveyed)
}

func (c *Coordinator) Complete() (model.Ring, error) {
	value, err := c.state.Transition(model.RingSurveyed, model.RingComplete)
	if err != nil {
		return model.Ring{}, err
	}
	operations := c.state.Operations()
	if latest, ok := model.LatestOperation(operations); ok {
		c.state.FinishOperation(latest.ID, "complete", fmt.Sprintf("ring %d completed", value.Number))
	}
	return value, nil
}
