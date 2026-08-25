package segment_test

import (
	"testing"

	"github.com/wyw14/cry-135/internal/model"
	"github.com/wyw14/cry-135/internal/segment"
)

// memRingEvidence records the last completeness flag the coordinator pushed
// onto the ring evidence integration so tests can assert that an incomplete
// current ring never marks itself as segment locked.
type memRingEvidence struct {
	ringID  string
	locked  bool
	updates int
}

func (m *memRingEvidence) ApplySegmentProof(ringID string, complete bool) (model.Ring, error) {
	m.ringID = ringID
	m.locked = complete
	m.updates++
	return model.Ring{ID: ringID, SegmentLocked: complete}, nil
}

// memWriter is a no-op durable proof writer so the coordinator never touches
// the filesystem during these tests.
type memWriter struct{}

func (memWriter) Append(kind, ringID string, payload any) (string, error) { return "mem", nil }

// TestSegmentLockEvidenceScopedByRing reproduces the reported incident: the
// last two segments of the current ring are still unlocked, yet the audit
// returned lock receipts belonging to the previous ring at the same assembly
// positions. The current ring's lock evidence must therefore be incomplete,
// which keeps thrust from resuming.
func TestSegmentLockEvidenceScopedByRing(t *testing.T) {
	const required = 6
	state := segment.NewState(required)
	evidence := &memRingEvidence{}
	coordinator := segment.NewCoordinator(segment.NewErector(state), memWriter{}, evidence)

	// Previous ring, fully locked at every position.
	previous := model.Ring{ID: "ring-previous", Stroke: 5, Phase: model.RingAssembling}
	for position := 1; position <= required; position++ {
		if _, err := coordinator.LockPosition(previous, position, 320); err != nil {
			t.Fatalf("LockPosition previous position %d: %v", position, err)
		}
	}
	if err := coordinator.RequireComplete(previous); err != nil {
		t.Fatalf("previous ring should be complete: %v", err)
	}

	// Current ring, same assembly positions but only the first two segments
	// are locked. The remaining durable receipts from the previous ring must
	// NOT complete the current ring's evidence.
	current := model.Ring{ID: "ring-current", Stroke: 6, Phase: model.RingAssembling}
	for position := 1; position <= 2; position++ {
		if _, err := coordinator.LockPosition(current, position, 320); err != nil {
			t.Fatalf("LockPosition current position %d: %v", position, err)
		}
	}

	if got := len(coordinator.Pending(current.ID)); got != required-2 {
		t.Fatalf("current ring pending positions = %d, want %d", got, required-2)
	}
	if coordinator.RequireComplete(current) == nil {
		t.Fatal("current ring with incomplete locks must not be considered complete")
	}
	if state.Complete(current.ID, current.Stroke) {
		t.Fatal("previous ring proofs must not complete the current ring")
	}
	// The two positions actually locked on the current ring must still be
	// visible so the operator can finish them — the proof did not vanish, it
	// is just no longer borrowed from the previous ring.
	proofs := coordinator.Proofs(current.ID)
	if len(proofs) != 2 {
		t.Fatalf("current ring recorded proofs = %d, want 2", len(proofs))
	}
}

// TestSegmentLockEvidenceRejectsStaleGeneration ensures that even when a ring
// identity is reused, advancing the stroke invalidates the previous
// generation's lock receipts.
func TestSegmentLockEvidenceRejectsStaleGeneration(t *testing.T) {
	const required = 6
	state := segment.NewState(required)
	coordinator := segment.NewCoordinator(segment.NewErector(state), memWriter{}, &memRingEvidence{})

	original := model.Ring{ID: "ring-reused", Stroke: 3, Phase: model.RingAssembling}
	for position := 1; position <= required; position++ {
		if _, err := coordinator.LockPosition(original, position, 320); err != nil {
			t.Fatalf("LockPosition position %d: %v", position, err)
		}
	}
	advanced := model.Ring{ID: original.ID, Stroke: original.Stroke + 1, Phase: model.RingAssembling}
	if state.Complete(advanced.ID, advanced.Stroke) {
		t.Fatal("stale generation receipts must not complete the advanced ring")
	}
	if err := coordinator.RequireComplete(advanced); err == nil {
		t.Fatal("advanced generation must require fresh lock proof")
	}
}

// TestSegmentLockProofsDoNotLeakAcrossRings guards the storage layer: proofs
// recorded for one ring must never be returned when querying a different ring.
func TestSegmentLockProofsDoNotLeakAcrossRings(t *testing.T) {
	const required = 6
	state := segment.NewState(required)
	coordinator := segment.NewCoordinator(segment.NewErector(state), memWriter{}, &memRingEvidence{})

	previous := model.Ring{ID: "ring-a", Stroke: 1, Phase: model.RingAssembling}
	for position := 1; position <= required; position++ {
		if _, err := coordinator.LockPosition(previous, position, 300); err != nil {
			t.Fatalf("LockPosition ring-a position %d: %v", position, err)
		}
	}
	current := model.Ring{ID: "ring-b", Stroke: 2, Phase: model.RingAssembling}
	if got := len(coordinator.Proofs(current.ID)); got != 0 {
		t.Fatalf("current ring proofs leaked %d entries from previous ring", got)
	}
}
