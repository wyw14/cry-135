package interlock

import (
	"testing"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

func TestAdvancePermitRequiresIndependentPressureSources(t *testing.T) {
	samples := []model.PressureSample{
		{ID: "raw", RingID: "ring-1", SourceID: "pt-a", Kind: "raw", ValueBar: 2.4, ObservedAt: time.Unix(1, 0)},
		{ID: "converted", RingID: "ring-1", SourceID: "pt-a", Kind: "converted-earth-pressure", ValueBar: 2.5, ObservedAt: time.Unix(2, 0)},
	}
	permit := PressurePermit("ring-1", samples, true, 2)
	if permit.Granted {
		t.Fatalf("one transducer counted as independent sources: %+v", permit)
	}
}
