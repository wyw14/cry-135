package service_test

import (
	"testing"

	"github.com/wyw14/cry-135/internal/model"
	"github.com/wyw14/cry-135/internal/service"
)

// TestRingCannotResumeThrustWithoutCompleteSegmentLocks reproduces the reported
// incident: the previous ring's segment lock receipts must not satisfy the
// current ring's lock requirement, so the current ring cannot advance to
// grouting (and therefore cannot resume thrust) until its own lock evidence is
// complete.
func TestRingCannotResumeThrustWithoutCompleteSegmentLocks(t *testing.T) {
	runtime, _, err := service.RecoverRuntime(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()

	// Previous ring: complete the full lifecycle so its lock receipts exist
	// at every assembly position.
	if _, err := runtime.RunDemonstration(1); err != nil {
		t.Fatalf("previous ring demonstration: %v", err)
	}
	previous := runtime.RingState.Current()
	if previous.Phase != model.RingComplete {
		t.Fatalf("previous ring phase = %s, want complete", previous.Phase)
	}

	// Current ring: drive it into the assembly phase but leave the last two
	// segments unlocked, exactly the scenario where thrust resumed early.
	if _, err := runtime.PrepareRing(2); err != nil {
		t.Fatalf("prepare current ring: %v", err)
	}
	if _, err := runtime.StabilizePressure(); err != nil {
		t.Fatalf("stabilize pressure: %v", err)
	}
	if _, err := runtime.StartExcavation(); err != nil {
		t.Fatalf("start excavation: %v", err)
	}
	if _, err := runtime.BeginAssembly(); err != nil {
		t.Fatalf("begin assembly: %v", err)
	}
	current := runtime.RingState.Current()
	if current.Phase != model.RingAssembling {
		t.Fatalf("current ring phase = %s, want assembling", current.Phase)
	}

	// Lock only the first four of six segments. The remaining two positions
	// would otherwise be borrowed from the previous ring's receipts.
	for _, position := range runtime.Segments.Pending(current.ID) {
		if position > 4 {
			break
		}
		if _, err := runtime.Segments.LockPosition(current, position, 320); err != nil {
			t.Fatalf("lock position %d: %v", position, err)
		}
		current = runtime.RingState.Current()
	}

	pending := runtime.Segments.Pending(current.ID)
	if len(pending) == 0 {
		t.Fatal("current ring must still have unlocked segments")
	}

	// The gate that gates grouting (and thus thrust resumption) must reject an
	// incomplete current ring, regardless of the previous ring's receipts.
	if err := runtime.Assembly.Complete(current); err == nil {
		t.Fatal("assembly gate must reject current ring with incomplete segment locks")
	}

	// The ring evidence flag must reflect that the current ring is not locked.
	if current.SegmentLocked {
		t.Fatal("current ring must not be marked segment locked")
	}
	// A direct grouting transition must be blocked for the same reason.
	if _, err := runtime.Rings.BeginGrouting(); err == nil {
		t.Fatal("current ring must not advance to grouting with incomplete locks")
	}

	// Audit: the proofs visible for the current ring must be exactly the four
	// it actually locked, not the previous ring's six.
	proofs := runtime.Segments.Proofs(current.ID)
	if len(proofs) != 4 {
		t.Fatalf("current ring audit returned %d proofs, want 4 (no leakage from previous ring)", len(proofs))
	}
	for _, proof := range proofs {
		if proof.RingID != current.ID {
			t.Fatalf("audit proof ring_id = %s, want current ring %s", proof.RingID, current.ID)
		}
	}

	// Completing the remaining two segments restores the lock evidence, after
	// which the gate passes and thrust resumption is no longer blocked.
	for _, position := range runtime.Segments.Pending(current.ID) {
		if _, err := runtime.Segments.LockPosition(current, position, 320); err != nil {
			t.Fatalf("finish position %d: %v", position, err)
		}
		current = runtime.RingState.Current()
	}
	if err := runtime.Assembly.Complete(current); err != nil {
		t.Fatalf("assembly gate must accept current ring once locks are complete: %v", err)
	}
}

// TestSegmentLockProofsScopedByRingID guards the audit directly: after two
// rings, querying the current ring's proofs must never surface the previous
// ring's receipts at the same positions.
func TestSegmentLockProofsScopedByRingID(t *testing.T) {
	runtime, _, err := service.RecoverRuntime(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	if _, err := runtime.RunDemonstration(1); err != nil {
		t.Fatal(err)
	}
	previous := runtime.RingState.Current()
	if _, err := runtime.PrepareRing(2); err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.StabilizePressure(); err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.StartExcavation(); err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.BeginAssembly(); err != nil {
		t.Fatal(err)
	}
	current := runtime.RingState.Current()
	// Before any current-ring locks, the audit must be empty even though the
	// previous ring was fully locked at the same positions.
	if got := runtime.Segments.Proofs(current.ID); len(got) != 0 {
		t.Fatalf("current ring leaked %d proofs from previous ring %s", len(got), previous.ID)
	}
	// Pending must list all positions for the current ring.
	if got := len(runtime.Segments.Pending(current.ID)); got == 0 {
		t.Fatal("current ring must report all positions pending before locking")
	}
}
