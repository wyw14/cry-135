package pressure

import (
	"testing"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

func sample(source string, value float64, at time.Time) model.PressureSample {
	return model.PressureSample{ID: source + "-" + at.Format("15:04:05.000"), RingID: "ring-1", SourceID: source, Kind: "raw", ValueBar: value, Revision: "rev", ObservedAt: at}
}

func TestEvaluateWindowContinuousStable(t *testing.T) {
	start := time.Date(2026, 8, 26, 9, 0, 0, 0, time.UTC)
	samples := []model.PressureSample{
		sample("pt-a", 2.42, start),
		sample("pt-b", 2.39, start.Add(1*time.Second)),
		sample("pt-a", 2.41, start.Add(2*time.Second)),
		sample("pt-b", 2.40, start.Add(3*time.Second)),
		sample("pt-a", 2.42, start.Add(4*time.Second)),
	}
	result, err := EvaluateWindow(samples, 2.2, 2.6, 3*time.Second, 1500*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Stable {
		t.Fatalf("expected stable window, got %+v", result)
	}
}

func TestEvaluateWindowSamplingGapBreaksStability(t *testing.T) {
	start := time.Date(2026, 8, 26, 9, 0, 0, 0, time.UTC)
	// Samples are nominal before a one-minute outage, then a single nominal
	// value resumes. The first-to-last span is long, and every value is in
	// range, so the old code granted stability. The gap must interrupt the
	// continuous-stable determination.
	samples := []model.PressureSample{
		sample("pt-a", 2.42, start),
		sample("pt-b", 2.40, start.Add(1*time.Second)),
		sample("pt-a", 2.41, start.Add(2*time.Second)),
		// one-minute sampling gap here
		sample("pt-a", 2.42, start.Add(2*time.Second+1*time.Minute)),
	}
	result, err := EvaluateWindow(samples, 2.2, 2.6, 3*time.Second, 1500*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if result.Stable {
		t.Fatalf("expected sampling gap to break stability, got %+v", result)
	}
}

func TestEvaluateWindowRecoversAfterGapDwell(t *testing.T) {
	start := time.Date(2026, 8, 26, 9, 0, 0, 0, time.UTC)
	// After the gap, a fresh contiguous run spanning dwell re-establishes
	// stability. This confirms the gap interrupts rather than poisoning the
	// window forever, so recovery is still reachable.
	samples := []model.PressureSample{
		sample("pt-a", 2.42, start),
		sample("pt-b", 2.40, start.Add(1*time.Second)),
		// one-minute sampling gap here
		sample("pt-a", 2.41, start.Add(1*time.Second+1*time.Minute)),
		sample("pt-b", 2.40, start.Add(1*time.Second+1*time.Minute+1500*time.Millisecond)),
		sample("pt-a", 2.42, start.Add(1*time.Second+1*time.Minute+3*time.Second)),
		sample("pt-b", 2.41, start.Add(1*time.Second+1*time.Minute+4*time.Second)),
	}
	result, err := EvaluateWindow(samples, 2.2, 2.6, 3*time.Second, 1500*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Stable {
		t.Fatalf("expected stability to recover after gap dwell, got %+v", result)
	}
}

func TestEvaluateWindowCoordinatorHonoursMaximumGap(t *testing.T) {
	// Guards against the coordinator hard-coding maximumGap. A gap of one minute
	// is larger than any reasonable configured maximumGap, so stability must be
	// denied even when the coordinator wraps EvaluateWindow.
	state := NewState()
	coordinator := NewCoordinator(state)
	start := time.Date(2026, 8, 26, 9, 0, 0, 0, time.UTC)
	values := []model.PressureSample{
		sample("pt-a", 2.42, start),
		sample("pt-b", 2.40, start.Add(1*time.Second)),
		sample("pt-a", 2.41, start.Add(2*time.Second+1*time.Minute)),
	}
	for _, value := range values {
		state.Add(value)
	}
	result, err := coordinator.Stable("ring-1", 2.2, 2.6, 3*time.Second, 1500*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if result.Stable {
		t.Fatalf("expected coordinator to honour maximumGap and deny stability, got %+v", result)
	}
}
