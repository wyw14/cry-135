package service

import (
	"testing"

	"github.com/wyw14/cry-135/internal/journal"
	"github.com/wyw14/cry-135/internal/model"
)

func TestRecoveryLoadsRingFencingBeforeExcavation(t *testing.T) {
	directory := t.TempDir()
	store, err := journal.Open(directory)
	if err != nil {
		t.Fatal(err)
	}
	ringValue := model.Ring{ID: "ring-7", Number: 7, Phase: model.RingExcavating, Stroke: 7, CommandEpoch: 11, Owner: "owner-7"}
	if err := journal.NewIntegration(store).RecordRing(ringValue); err != nil {
		t.Fatal(err)
	}
	observed := model.Ring{}
	runtime, report, err := RecoverRuntime(directory, func(value model.Ring) error {
		observed = value
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	if observed.ID != ringValue.ID || observed.Owner != ringValue.Owner || observed.Stroke != ringValue.Stroke {
		t.Fatalf("worker started before fence load: %+v", observed)
	}
	if !report.FenceLoaded || !report.WorkersStarted {
		t.Fatalf("incomplete recovery report: %+v", report)
	}
}
