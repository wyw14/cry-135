package advance

import (
	"errors"

	"github.com/wyw14/cry-135/internal/model"
)

type RecoveryRecord struct {
	RingID     string  `json:"ring_id"`
	Generation int64   `json:"generation"`
	ThrustKN   float64 `json:"thrust_kn"`
	Active     bool    `json:"active"`
}

func ExportRecovery(state *State) RecoveryRecord {
	current := state.Current()
	return RecoveryRecord{RingID: current.RingID, Generation: current.Generation, ThrustKN: current.ThrustKN, Active: current.Active}
}

func ValidateRecovery(record RecoveryRecord, ringValue model.Ring) error {
	if record.RingID != ringValue.ID {
		return errors.New("advance recovery belongs to another ring")
	}
	if record.Generation != ringValue.Stroke {
		return errors.New("advance recovery generation is stale")
	}
	if record.ThrustKN < 0 {
		return errors.New("recovered thrust cannot be negative")
	}
	if ringValue.Phase != model.RingExcavating && record.Active {
		return errors.New("inactive ring cannot recover an active ramp")
	}
	return nil
}

func RestoreRecovery(state *State, record RecoveryRecord, ringValue model.Ring) error {
	if err := ValidateRecovery(record, ringValue); err != nil {
		return err
	}
	state.Set(record.RingID, record.Generation, record.ThrustKN, record.Active)
	return nil
}
