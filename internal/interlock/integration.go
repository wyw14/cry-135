package interlock

import (
	"errors"

	"github.com/wyw14/cry-135/internal/model"
)

type Integration struct {
	coordinator *Coordinator
}

func NewIntegration(coordinator *Coordinator) *Integration {
	return &Integration{coordinator: coordinator}
}

func (i *Integration) StartEvidence(ringValue model.Ring) (model.Permit, error) {
	pressure, err := i.coordinator.Require(ringValue.ID, "face-pressure")
	if err != nil {
		return model.Permit{}, err
	}
	advance, err := i.coordinator.Require(ringValue.ID, "advance")
	if err != nil {
		return model.Permit{}, err
	}
	combined := model.Permit{ID: advance.ID, RingID: ringValue.ID, Kind: "excavation-start", Granted: pressure.Granted && advance.Granted, Evidence: append(append([]string(nil), pressure.Evidence...), advance.Evidence...), Reasons: append(append([]string(nil), pressure.Reasons...), advance.Reasons...), CreatedAt: advance.CreatedAt}
	if !combined.Granted {
		return combined, errors.New("excavation start evidence is incomplete")
	}
	return combined, nil
}

func (i *Integration) AssemblyEvidence(ringValue model.Ring, cutter, conveyor model.EquipmentState) model.Permit {
	permit := model.Permit{ID: ringValue.ID + "-assembly", RingID: ringValue.ID, Kind: "assembly", Granted: true}
	if cutter.Running || !cutter.Healthy {
		permit.Granted = false
		permit.Reasons = append(permit.Reasons, cutter.Message)
	}
	if conveyor.Running || !conveyor.Healthy {
		permit.Granted = false
		permit.Reasons = append(permit.Reasons, conveyor.Message)
	}
	permit.Evidence = []string{cutter.Name, conveyor.Name}
	return permit
}

func (i *Integration) Blocked(ringID string) []string {
	return i.coordinator.state.Blocked(ringID)
}
