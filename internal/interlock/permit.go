package interlock

import (
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-135/internal/model"
)

func PressurePermit(ringID string, samples []model.PressureSample, stable bool, requiredSources int) model.Permit {
	seen := map[string]struct{}{}
	for _, sample := range samples {
		if sample.RingID == ringID {
			seen[sample.SourceID+":"+sample.Kind] = struct{}{}
		}
	}
	sources := make([]string, 0, len(seen))
	for sourceID := range seen {
		sources = append(sources, sourceID)
	}
	sort.Strings(sources)
	permit := model.Permit{ID: uuid.NewString(), RingID: ringID, Kind: "face-pressure", Granted: stable && len(sources) >= requiredSources, Evidence: sources, CreatedAt: time.Now().UTC()}
	if !stable {
		permit.Reasons = append(permit.Reasons, "pressure dwell is not continuous")
	}
	if len(sources) < requiredSources {
		permit.Reasons = append(permit.Reasons, "pressure sources are not independent")
	}
	return permit
}

func AdvancePermit(ringValue model.Ring, cutter model.EquipmentState, conveyor model.EquipmentState, pressure model.Permit) model.Permit {
	permit := model.Permit{ID: uuid.NewString(), RingID: ringValue.ID, Kind: "advance", Granted: true, CreatedAt: time.Now().UTC()}
	if !pressure.Granted {
		permit.Granted = false
		permit.Reasons = append(permit.Reasons, pressure.Reasons...)
	}
	if !cutter.Healthy {
		permit.Granted = false
		permit.Reasons = append(permit.Reasons, cutter.Message)
	}
	if !conveyor.Healthy {
		permit.Granted = false
		permit.Reasons = append(permit.Reasons, conveyor.Message)
	}
	if ringValue.Phase != model.RingPrepared && ringValue.Phase != model.RingExcavating {
		permit.Granted = false
		permit.Reasons = append(permit.Reasons, "ring phase blocks advance")
	}
	permit.Evidence = []string{pressure.ID, cutter.Name, conveyor.Name}
	return permit
}

func RequireGranted(permit model.Permit) error {
	if permit.Granted {
		return nil
	}
	if len(permit.Reasons) == 0 {
		return errors.New("interlock permit denied")
	}
	return errors.New(permit.Reasons[0])
}
