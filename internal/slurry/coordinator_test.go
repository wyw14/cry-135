package slurry

import (
	"testing"
)

// newCircuit builds a coordinator whose slurry circuit is running on the
// discharge line, the state in which a pump-fault bypass switchover begins.
func newCircuit(t *testing.T) *Coordinator {
	t.Helper()
	state := NewState()
	coordinator := NewCoordinator(state, NewLeaseBook(100))
	if _, err := coordinator.Start("ring-1", 18); err != nil {
		t.Fatalf("start: %v", err)
	}
	return coordinator
}

// TestSwitchToBypassIsolatesBeforeOpening locks in the safety sequencing that
// the face-pressure reversal depended on being wrong: the discharge branch
// must be isolated and its flow driven to zero before the bypass is ever
// energized. Reversing that order momentarily routes both lines at once,
// reversing the face pressure and tripping the alarm.
func TestSwitchToBypassIsolatesBeforeOpening(t *testing.T) {
	coordinator := newCircuit(t)

	circuit, err := coordinator.SwitchToBypass()
	if err != nil {
		t.Fatalf("switch: %v", err)
	}

	// Final route state: discharge sealed, flow zeroed, bypass carrying flow.
	if circuit.DischargeOpen {
		t.Fatal("discharge valve must be closed after switchover")
	}
	if !circuit.DischargeIsolated {
		t.Fatal("discharge branch must be isolated after switchover")
	}
	if circuit.FlowM3Minute != 0 {
		t.Fatalf("flow = %v, want 0", circuit.FlowM3Minute)
	}
	if !circuit.BypassOpen {
		t.Fatal("bypass valve must be open after switchover")
	}

	// The decisive invariant: at no recorded point may both lines have been
	// open at the same time. The old implementation recorded exactly such an
	// overlap (bypass open, discharge still open, flow at 18) during the
	// switchover window.
	for index, sample := range coordinator.state.History() {
		if sample.BypassOpen && sample.DischargeOpen {
			t.Fatalf("history[%d]: bypass and discharge both open (flow=%v) — overlap must never occur", index, sample.FlowM3Minute)
		}
	}

	// And confirm the ordering within the history: the isolated sample must
	// precede the bypass-open sample.
	isolatedAt, bypassAt := -1, -1
	for index, sample := range coordinator.state.History() {
		if sample.DischargeIsolated && !sample.DischargeOpen && sample.FlowM3Minute == 0 && isolatedAt == -1 {
			isolatedAt = index
		}
		if sample.BypassOpen && bypassAt == -1 {
			bypassAt = index
		}
	}
	if isolatedAt == -1 {
		t.Fatal("history lacks an isolated sample")
	}
	if bypassAt == -1 {
		t.Fatal("history lacks a bypass-open sample")
	}
	if bypassAt < isolatedAt {
		t.Fatalf("bypass opened at history[%d] before isolation at history[%d]", bypassAt, isolatedAt)
	}
}

// TestOpenBypassRejectsLiveDischarge ensures the bypass cannot be energized
// directly while the discharge branch is still live, so a caller that skips
// SwitchToBypass cannot recreate the overlap the hard interlock is meant to
// forbid.
func TestOpenBypassRejectsLiveDischarge(t *testing.T) {
	coordinator := newCircuit(t)

	if _, err := coordinator.OpenBypass(); err == nil {
		t.Fatal("open bypass accepted while discharge is still live")
	}

	// Isolating first clears the precondition and lets the bypass open.
	if _, err := coordinator.IsolateDischarge(); err != nil {
		t.Fatalf("isolate: %v", err)
	}
	circuit, err := coordinator.OpenBypass()
	if err != nil {
		t.Fatalf("open bypass after isolation: %v", err)
	}
	if !circuit.BypassOpen || circuit.DischargeOpen || circuit.FlowM3Minute != 0 {
		t.Fatalf("post-bypass state = %+v", circuit)
	}
}
