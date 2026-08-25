package pressure

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-135/internal/model"
)

type PermitFactory struct {
	coordinator *Coordinator
}

func NewPermitFactory(coordinator *Coordinator) *PermitFactory {
	return &PermitFactory{coordinator: coordinator}
}

func (f *PermitFactory) Build(ringID string, minimum, maximum float64, dwell, maximumGap time.Duration) (model.Permit, error) {
	result, err := f.coordinator.Stable(ringID, minimum, maximum, dwell, maximumGap)
	if err != nil {
		return model.Permit{}, err
	}
	sources := IndependentSources(f.coordinator.state.Samples(ringID))
	permit := model.Permit{ID: uuid.NewString(), RingID: ringID, Kind: "face-pressure", Granted: result.Stable && len(sources) >= 2, Evidence: append([]string(nil), sources...), CreatedAt: time.Now().UTC()}
	if !result.Stable {
		permit.Reasons = append(permit.Reasons, "pressure window is not stable")
	}
	if len(sources) < 2 {
		permit.Reasons = append(permit.Reasons, "independent pressure sources are insufficient")
	}
	return permit, nil
}

func (f *PermitFactory) Require(ringID string, minimum, maximum float64, dwell, maximumGap time.Duration) (model.Permit, error) {
	permit, err := f.Build(ringID, minimum, maximum, dwell, maximumGap)
	if err != nil {
		return model.Permit{}, err
	}
	if !permit.Granted {
		return permit, errors.New("face pressure permit denied")
	}
	return permit, nil
}

func (f *PermitFactory) Sources(ringID string) []string {
	return IndependentSources(f.coordinator.state.Samples(ringID))
}
