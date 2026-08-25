package service

import (
	"errors"

	"github.com/wyw14/cry-135/internal/journal"
	"github.com/wyw14/cry-135/internal/model"
	"github.com/wyw14/cry-135/internal/ring"
)

type StartHook func(model.Ring) error

type RecoveryReport struct {
	RingLoaded       bool  `json:"ring_loaded"`
	FenceLoaded      bool  `json:"fence_loaded"`
	WorkersStarted   bool  `json:"workers_started"`
	ReplayedEvents   int   `json:"replayed_events"`
	SnapshotSequence int64 `json:"snapshot_sequence"`
}

func RecoverRuntime(directory string, start StartHook) (*Runtime, RecoveryReport, error) {
	store, err := journal.Open(directory)
	if err != nil {
		return nil, RecoveryReport{}, err
	}
	runtime := newRuntimeWithStore(store)
	replayed, replayErr := runtime.JournalView.Replay().Run(0, map[string]journal.Handler{})
	if replayErr != nil {
		return nil, RecoveryReport{}, replayErr
	}
	report := RecoveryReport{ReplayedEvents: int(replayed), SnapshotSequence: store.State().Snapshot().Sequence}
	ringValue, err := runtime.JournalView.RecoverLatestRing()
	if err != nil {
		if store.State().Count() == 0 {
			return runtime, report, nil
		}
		return nil, report, err
	}
	if ringValue.Owner == "" || ringValue.Stroke <= 0 {
		return nil, report, errors.New("recovered ring fence is incomplete")
	}
	runtime.RingState.Replace(ringValue)
	report.RingLoaded = true
	report.FenceLoaded = runtime.RingState.Accepts(ringValue.Owner, ringValue.Stroke, ringValue.CommandEpoch)
	if !report.FenceLoaded {
		return nil, report, errors.New("recovered ring fence rejected")
	}
	if start != nil {
		if err := start(runtime.RingState.Current()); err != nil {
			return nil, report, err
		}
		report.WorkersStarted = true
	}
	return runtime, report, nil
}

func ExportRuntime(runtime *Runtime) (ring.Snapshot, error) {
	snapshot := runtime.RingState.Snapshot()
	if err := ring.ValidateSnapshot(snapshot); err != nil {
		return ring.Snapshot{}, err
	}
	if _, err := runtime.Journal.SaveSnapshot(snapshot); err != nil {
		return ring.Snapshot{}, err
	}
	return snapshot, nil
}
