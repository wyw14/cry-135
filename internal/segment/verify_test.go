package segment

import "testing"

func TestCurrentRingThrustRequiresCurrentSegmentLockProof(t *testing.T) {
	state := NewState(2)
	state.Record(LockProof{ID: "a", RingID: "ring-previous", Generation: 1, Position: 1, TorqueNM: 320, Durable: true})
	state.Record(LockProof{ID: "b", RingID: "ring-previous", Generation: 1, Position: 2, TorqueNM: 320, Durable: true})
	if state.Complete("ring-current", 2) {
		t.Fatal("prior ring segment locks released current ring thrust gate")
	}
}
