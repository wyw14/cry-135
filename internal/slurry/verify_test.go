package slurry

import "testing"

func TestSlurryBypassWaitsForDischargeIsolation(t *testing.T) {
	state := NewState()
	coordinator := NewCoordinator(state, NewLeaseBook(100))
	if _, err := coordinator.Start("ring-1", 18); err != nil {
		t.Fatal(err)
	}
	if _, err := coordinator.SwitchToBypass(); err != nil {
		t.Fatal(err)
	}
	for _, value := range state.History() {
		if value.BypassOpen && value.DischargeOpen {
			t.Fatalf("bypass and discharge overlapped: %+v", value)
		}
	}
	current := state.Current()
	if !current.BypassOpen || !current.DischargeIsolated || current.DischargeOpen {
		t.Fatalf("unsafe final route: %+v", current)
	}
}
