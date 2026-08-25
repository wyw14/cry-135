package survey

import (
	"errors"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

type RingEvidence interface {
	ReviseSurvey(revision string) (model.Ring, error)
}

type DurableWriter interface {
	Append(kind, ringID string, payload any) (string, error)
}

type Coordinator struct {
	align  *AlignmentService
	rings  RingEvidence
	writer DurableWriter
}

func NewCoordinator(align *AlignmentService, rings RingEvidence, writer DurableWriter) *Coordinator {
	return &Coordinator{align: align, rings: rings, writer: writer}
}

func (c *Coordinator) Revise(ringID string) (string, error) {
	revision := c.align.Revise(ringID)
	if _, err := c.rings.ReviseSurvey(revision); err != nil {
		return "", err
	}
	if _, err := c.writer.Append("survey-revision", ringID, map[string]string{"revision": revision}); err != nil {
		return "", err
	}
	return revision, nil
}

func (c *Coordinator) Sample(ringID, station string, horizontal, vertical, roll float64) (Measurement, error) {
	revision := c.align.state.Revision(ringID)
	return c.align.Observe(ringID, revision, station, horizontal, vertical, roll, time.Now().UTC())
}

func (c *Coordinator) RequireStable(ringID string, tolerance float64, minimumSamples int) (Alignment, error) {
	result := c.align.Evaluate(ringID, tolerance, minimumSamples)
	if !result.Stable {
		return result, errors.New("alignment window is not stable")
	}
	if _, err := c.writer.Append("alignment-proof", ringID, result); err != nil {
		return result, err
	}
	return result, nil
}

func (c *Coordinator) Alignment(ringID string, tolerance float64, minimumSamples int) Alignment {
	return c.align.Evaluate(ringID, tolerance, minimumSamples)
}

func (c *Coordinator) Measurements(ringID string) []Measurement {
	return c.align.state.All(ringID)
}

func (c *Coordinator) Equipment(ringID string) model.EquipmentState {
	return c.align.state.Equipment(ringID)
}
