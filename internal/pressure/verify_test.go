package pressure

import (
	"testing"
	"time"
)

func TestFacePressureWindowBreaksOnTelemetryGap(t *testing.T) {
	state := NewState()
	coordinator := NewCoordinator(state)
	start := time.Unix(1000, 0).UTC()
	if _, err := coordinator.Observe("ring-1", "pt-a", "raw", "rev-1", 2.4, start); err != nil {
		t.Fatal(err)
	}
	if _, err := coordinator.Observe("ring-1", "pt-a", "raw", "rev-1", 2.4, start.Add(10*time.Second)); err != nil {
		t.Fatal(err)
	}
	result, err := coordinator.Stable("ring-1", 2.2, 2.6, 5*time.Second, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if result.Stable {
		t.Fatalf("telemetry gap counted as stable dwell: %+v", result)
	}
}
