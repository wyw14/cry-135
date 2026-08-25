package service_test

import (
	"testing"

	"github.com/wyw14/cry-135/internal/model"
	"github.com/wyw14/cry-135/internal/service"
)

// TestStartExcavationBlocksPumpGroupWhenReturnLineExhausted verifies that a
// task whose return-slurry route is not granted cannot start the pump group.
// The lease book is saturated up front, so StartExcavation must be denied the
// advance lease and must leave the cutter, conveyor and advance ramp stopped
// rather than stacking flow on the return line.
func TestStartExcavationBlocksPumpGroupWhenReturnLineExhausted(t *testing.T) {
	runtime, _, err := service.RecoverRuntime(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	if _, err := runtime.PrepareRing(1); err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.StabilizePressure(); err != nil {
		t.Fatal(err)
	}
	// Saturate the return line so the advance route cannot be granted. A full
	// book models the concurrent pipeline-flush operation holding capacity.
	if _, err := runtime.Slurry.ReserveReturnLine("flush:existing", runtime.Slurry.Available()); err != nil {
		t.Fatalf("flush reserve failed: %v", err)
	}

	if _, err := runtime.StartExcavation(); err == nil {
		t.Fatal("StartExcavation must fail when the return-slurry route is not granted")
	}

	if cutter := runtime.Cutter.Equipment(); cutter.Running {
		t.Fatalf("cutter must not start without a granted return-line lease: %+v", cutter)
	}
	if conveyor := runtime.Conveyor.Equipment(); conveyor.Running {
		t.Fatalf("conveyor must not start without a granted return-line lease: %+v", conveyor)
	}
	if advance := runtime.Advance.Equipment(); advance.Running {
		t.Fatalf("advance must not start without a granted return-line lease: %+v", advance)
	}
	if ringValue := runtime.RingState.Current(); ringValue.Phase == model.RingExcavating {
		t.Fatalf("ring must not be excavating when the route is denied: %s", ringValue.Phase)
	}
}
