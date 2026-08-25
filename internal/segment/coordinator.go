package segment

import (
	"errors"

	"github.com/wyw14/cry-135/internal/model"
)

type DurableProofWriter interface {
	Append(kind, ringID string, payload any) (string, error)
}

type RingEvidence interface {
	ApplySegmentProof(ringID string, complete bool) (model.Ring, error)
}

type Coordinator struct {
	erector *Erector
	writer  DurableProofWriter
	rings   RingEvidence
}

func NewCoordinator(erector *Erector, writer DurableProofWriter, rings RingEvidence) *Coordinator {
	return &Coordinator{erector: erector, writer: writer, rings: rings}
}

func (c *Coordinator) LockPosition(ringValue model.Ring, position int, torque float64) (LockProof, error) {
	if ringValue.Phase != model.RingAssembling {
		return LockProof{}, errors.New("ring is not in assembly phase")
	}
	proof, err := c.erector.Lock(ringValue.ID, ringValue.Stroke, position, torque, false)
	if err != nil {
		return LockProof{}, err
	}
	if _, err := c.writer.Append("segment-lock-proof", ringValue.ID, proof); err != nil {
		return LockProof{}, err
	}
	proof.Durable = true
	c.erector.state.Record(proof)
	complete := c.erector.Complete(ringValue.ID, ringValue.Stroke)
	if _, err := c.rings.ApplySegmentProof(ringValue.ID, complete); err != nil {
		return LockProof{}, err
	}
	return proof, nil
}

func (c *Coordinator) RequireComplete(ringValue model.Ring) error {
	if !c.erector.Complete(ringValue.ID, ringValue.Stroke) {
		return errors.New("current ring lacks durable segment lock proof")
	}
	return nil
}

func (c *Coordinator) Proofs(ringID string) []LockProof {
	return c.erector.state.Proofs(ringID)
}

func (c *Coordinator) Pending(ringID string) []int {
	return c.erector.Pending(ringID)
}

func (c *Coordinator) Equipment(ringValue model.Ring) model.EquipmentState {
	return c.erector.state.Equipment(ringValue.ID, ringValue.Stroke)
}
