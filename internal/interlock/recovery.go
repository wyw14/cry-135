package interlock

import (
	"errors"

	"github.com/wyw14/cry-135/internal/model"
)

type RecoveryRecord struct {
	RingID  string         `json:"ring_id"`
	Permits []model.Permit `json:"permits"`
}

func ExportRecovery(state *State, ringID string) RecoveryRecord {
	return RecoveryRecord{RingID: ringID, Permits: state.Permits(ringID)}
}

func RestoreRecovery(state *State, record RecoveryRecord, current model.Ring) error {
	if record.RingID != current.ID {
		return errors.New("interlock recovery belongs to another ring")
	}
	for _, permit := range record.Permits {
		if permit.RingID != current.ID {
			return errors.New("recovered permit crossed ring fence")
		}
		state.Record(permit)
	}
	for _, kind := range []string{"face-pressure", "advance"} {
		if LatestGranted(record, kind) {
			continue
		}
	}
	return nil
}

func LatestGranted(record RecoveryRecord, kind string) bool {
	for index := len(record.Permits) - 1; index >= 0; index-- {
		if record.Permits[index].Kind == kind {
			return record.Permits[index].Granted
		}
	}
	return false
}
