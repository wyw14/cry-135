package grout

import (
	"errors"

	"github.com/wyw14/cry-135/internal/model"
)

type DurableWriter interface {
	Append(kind, ringID string, payload any) (string, error)
}

type RingEvidence interface {
	ApplyGroutProof(ringID string, durable bool) (model.Ring, error)
}

type Coordinator struct {
	sequence *Sequence
	writer   DurableWriter
	rings    RingEvidence
}

func NewCoordinator(sequence *Sequence, writer DurableWriter, rings RingEvidence) *Coordinator {
	return &Coordinator{sequence: sequence, writer: writer, rings: rings}
}

func (c *Coordinator) Complete(ringValue model.Ring, target, increment, pressure float64) (Batch, error) {
	if ringValue.Phase != model.RingGrouting {
		return Batch{}, errors.New("ring is not grouting")
	}
	batch, err := c.sequence.Begin(ringValue.ID, ringValue.Stroke, target)
	if err != nil {
		return Batch{}, err
	}
	for batch.Status == "pumping" {
		batch, err = c.sequence.Pump(ringValue.ID, ringValue.Stroke, increment, pressure)
		if err != nil {
			return Batch{}, err
		}
	}
	batch, err = c.sequence.Seal(ringValue.ID, ringValue.Stroke)
	if err != nil {
		return Batch{}, err
	}
	if _, err := c.writer.Append("grout-proof", ringValue.ID, batch); err != nil {
		return Batch{}, err
	}
	if _, err := c.rings.ApplyGroutProof(ringValue.ID, true); err != nil {
		return Batch{}, err
	}
	return batch, nil
}

func (c *Coordinator) RequireComplete(ringValue model.Ring) error {
	if !c.sequence.Complete(ringValue.ID, ringValue.Stroke) {
		return errors.New("durable grout proof is missing")
	}
	return nil
}

func (c *Coordinator) Equipment(ringID string) model.EquipmentState {
	return c.sequence.state.Equipment(ringID)
}

func (c *Coordinator) Batches() []Batch {
	return c.sequence.state.All()
}
