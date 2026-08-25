package cutter

import (
	"testing"

	"github.com/wyw14/cry-135/internal/model"
)

func TestAdvancePreservesCutterTorqueTrip(t *testing.T) {
	cutterState := Snapshot{RingID: "ring-1", Generation: 1, Status: "tripped", Fault: "cutter torque trip"}
	conveyor := model.EquipmentState{Name: "screw-conveyor", RingID: "ring-1", Generation: 1, Mode: "ready", Healthy: true}
	if err := MergeEquipmentFailure(cutterState, conveyor); err == nil {
		t.Fatal("conveyor readiness erased cutter torque trip")
	}
}
