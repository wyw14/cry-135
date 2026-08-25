package segment

import (
	"testing"

	"github.com/wyw14/cry-135/internal/model"
)

// stubRingEvidence captures the completeness flag the segment coordinator
// reports back to the ring evidence integration, so tests can assert that an
// incomplete current ring never marks the ring as segment locked.
type stubRingEvidence struct {
	appliedRingID string
	appliedFlag   bool
}

func (s *stubRingEvidence) ApplySegmentProof(ringID string, complete bool) (model.Ring, error) {
	s.appliedRingID = ringID
	s.appliedFlag = complete
	return model.Ring{ID: ringID, SegmentLocked: complete}, nil
}

// stubWriter is a no-op durable proof writer used to satisfy the coordinator
// without touching the filesystem.
type stubWriter struct{}

func (stubWriter) Append(kind, ringID string, payload any) (string, error) {
	return "stub", nil
}

func TestSegmentLockEvidenceScopedByRingAndGeneration(t *testing.T) {
	const required = 6
	state := NewState(required)
	coordinator := NewCoordinator(NewErector(state), stubWriter{}, &stubRingEvidence{})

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

	// Current ring, same assembly positions as the previous ring but only the
	// first two segments are locked. The remaining durable receipts from the
	// previous ring must NOT complete the current ring's evidence.
	current := model.Ring{ID: "ring-current", Stroke: 6, Phase: model.RingAssembling}
	for position := 1; position <= 2; position++ {
		if _, err := coordinator.LockPosition(current, position, 320); err != nil {
			t.Fatalf("LockPosition current position %d: %v", position, err)
		}
	}

	pending := coordinator.Pending(current.ID)
	if len(pending) != required-2 {
		t.Fatalf("current ring pending positions = %d, want %d", len(pending), required-2)
	}
	if coordinator.RequireComplete(current) == nil {
		t.Fatal("current ring with incomplete locks must not be considered complete")
	}
	if state.Complete(current.ID, current.Stroke) {
		t.Fatal("previous ring proofs must not complete the current ring")
	}
}

func TestSegmentLockEvidenceRejectsStaleGeneration(t *testing.T) {
	const required = 6
	state := NewState(required)
	coordinator := NewCoordinator(NewErector(state), stubWriter{}, &stubRingEvidence{})

	// Lock the current ring fully, then advance the generation (a new stroke
	// for the same ring identity). The previous-generation receipts must not
	// satisfy the new generation's lock requirement.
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

func TestSegmentLockProofsDoNotLeakAcrossRings(t *testing.T) {
	const required = 6
	state := NewState(required)
	coordinator := NewCoordinator(NewErector(state), stubWriter{}, &stubRingEvidence{})

	previous := model.Ring{ID: "ring-a", Stroke: 1, Phase: model.RingAssembling}
	for position := 1; position <= required; position++ {
		if _, err := coordinator.LockPosition(previous, position, 300); err != nil {
			t.Fatalf("LockPosition ring-a position %d: %v", position, err)
		}
	}

	current := model.Ring{ID: "ring-b", Stroke: 2, Phase: model.RingAssembling}
	proofs := coordinator.Proofs(current.ID)
	if len(proofs) != 0 {
		t.Fatalf("current ring proofs leaked %d entries from previous ring", len(proofs))
	}
}

func TestSegmentRequireCompleteReportsIncomplete(t *testing.T) {
	const required = 6
	state := NewState(required)
	evidence := &stubRingEvidence{}
	coordinator := NewCoordinator(NewErector(state), stubWriter{}, evidence)

	current := model.Ring{ID: "ring-incomplete", Stroke: 4, Phase: model.RingAssembling}
	if _, err := coordinator.LockPosition(current, 1, 320); err != nil {
		t.Fatalf("LockPosition: %v", err)
	}

	err := coordinator.RequireComplete(current)
	if err == nil {
		t.Fatal("incomplete ring must not pass RequireComplete")
	}
	if evidence.appliedFlag {
		t.Fatal("incomplete ring must not be reported as segment locked to ring evidence")
	}
}
