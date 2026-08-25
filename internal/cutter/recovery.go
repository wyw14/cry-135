package cutter

import (
	"errors"

	"github.com/wyw14/cry-135/internal/model"
)

type RecoveryRecord struct {
	Snapshot Snapshot `json:"snapshot"`
}

func ExportRecovery(state *State) RecoveryRecord {
	return RecoveryRecord{Snapshot: state.Current()}
}

func RestoreRecovery(state *State, record RecoveryRecord, ringValue model.Ring) error {
	value := record.Snapshot
	if value.RingID != "" && value.RingID != ringValue.ID {
		return errors.New("cutter recovery belongs to another ring")
	}
	if value.Generation != 0 && value.Generation != ringValue.Stroke {
		return errors.New("cutter recovery generation is stale")
	}
	if value.RPM > 0 && ringValue.Phase != model.RingExcavating {
		return errors.New("recovered cutter cannot rotate outside excavation")
	}
	state.Set(value)
	return nil
}

func MergeEquipmentFailure(cutter Snapshot, downstream model.EquipmentState) error {
	if cutter.Fault != "" {
		return errors.New(cutter.Fault)
	}
	if !downstream.Healthy {
		return errors.New(downstream.Message)
	}
	return nil
}
