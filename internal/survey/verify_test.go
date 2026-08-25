package survey

import (
	"testing"
	"time"
)

func TestSurveyRevisionInvalidatesAlignmentWindow(t *testing.T) {
	state := NewState()
	service := NewAlignmentService(state)
	revisionOne := service.Revise("ring-1")
	for index := 0; index < 3; index++ {
		if _, err := service.Observe("ring-1", revisionOne, "old", 0.2, 0.1, 0.1, time.Unix(int64(index+1), 0)); err != nil {
			t.Fatal(err)
		}
	}
	if !service.Evaluate("ring-1", 1, 3).Stable {
		t.Fatal("first revision did not form a stable window")
	}
	revisionTwo := service.Revise("ring-1")
	if _, err := service.Observe("ring-1", revisionTwo, "new", 0.1, 0.1, 0.1, time.Unix(10, 0)); err != nil {
		t.Fatal(err)
	}
	result := service.Evaluate("ring-1", 1, 3)
	if result.Stable || result.SampleCount != 1 {
		t.Fatalf("prior revision leaked into new window: %+v", result)
	}
}
