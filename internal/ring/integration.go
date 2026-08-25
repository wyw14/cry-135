package ring

import (
	"errors"

	"github.com/wyw14/cry-135/internal/model"
)

type EvidenceIntegration struct {
	state *State
}

func NewEvidenceIntegration(state *State) *EvidenceIntegration {
	return &EvidenceIntegration{state: state}
}

func (i *EvidenceIntegration) ApplyPressurePermit(permit model.Permit) (model.Ring, error) {
	return i.state.Update(func(value *model.Ring) error {
		if permit.RingID != value.ID {
			return errors.New("pressure permit belongs to another ring")
		}
		if permit.Kind != "face-pressure" || !permit.Granted {
			return errors.New("pressure permit is not granted")
		}
		value.PressurePermit = true
		return nil
	})
}

func (i *EvidenceIntegration) ApplySegmentProof(ringID string, complete bool) (model.Ring, error) {
	return i.state.Update(func(value *model.Ring) error {
		if ringID != value.ID {
			return errors.New("segment proof belongs to another ring")
		}
		value.SegmentLocked = complete
		return nil
	})
}

func (i *EvidenceIntegration) ApplyGroutProof(ringID string, durable bool) (model.Ring, error) {
	return i.state.Update(func(value *model.Ring) error {
		if ringID != value.ID {
			return errors.New("grout proof belongs to another ring")
		}
		value.GroutDurable = durable
		return nil
	})
}

func (i *EvidenceIntegration) ReviseSurvey(revision string) (model.Ring, error) {
	if revision == "" {
		return model.Ring{}, errors.New("survey revision is required")
	}
	return i.state.Update(func(value *model.Ring) error {
		value.SurveyRevision = revision
		return nil
	})
}

func (i *EvidenceIntegration) RevokePressurePermit() model.Ring {
	value, _ := i.state.Update(func(value *model.Ring) error {
		value.PressurePermit = false
		return nil
	})
	return value
}
