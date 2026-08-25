package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/wyw14/cry-135/internal/cutter"
	"github.com/wyw14/cry-135/internal/interlock"
	"github.com/wyw14/cry-135/internal/model"
	"github.com/wyw14/cry-135/internal/pressure"
	"github.com/wyw14/cry-135/internal/slurry"
)

func (r *Runtime) PrepareRing(number int) (model.Ring, error) {
	ringValue, operation, err := r.Rings.Prepare(number)
	if err != nil {
		return model.Ring{}, err
	}
	if err := r.JournalView.RecordRing(ringValue); err != nil {
		return model.Ring{}, err
	}
	if _, err := r.Survey.Revise(ringValue.ID); err != nil {
		return model.Ring{}, err
	}
	if _, err := r.Slurry.Start(ringValue.ID, 18); err != nil {
		return model.Ring{}, err
	}
	r.RingState.FinishOperation(operation.ID, "prepared", fmt.Sprintf("ring %d prepared", number))
	return r.RingState.Current(), nil
}

func (r *Runtime) StabilizePressure() (model.Permit, error) {
	ringValue := r.RingState.Current()
	if ringValue.ID == "" {
		return model.Permit{}, errors.New("ring is not prepared")
	}
	now := time.Now().UTC()
	measurements := []struct {
		source string
		value  float64
		at     time.Time
	}{
		{"pt-a", 2.42, now.Add(-4 * time.Second)},
		{"pt-b", 2.39, now.Add(-3 * time.Second)},
		{"pt-a", 2.41, now.Add(-2 * time.Second)},
		{"pt-b", 2.40, now.Add(-time.Second)},
		{"pt-a", 2.42, now},
	}
	for _, measurement := range measurements {
		r.Pressure.SetSourceOnline(measurement.source, true)
		sample, err := r.Pressure.Observe(ringValue.ID, measurement.source, "raw", ringValue.SurveyRevision, measurement.value, measurement.at)
		if err != nil {
			return model.Permit{}, err
		}
		if measurement.source == "pt-a" && measurement.at.Equal(now) {
			derived := pressure.ConvertEarthPressure(sample, 1.05)
			r.PressureState.Add(derived)
		}
	}
	window, err := r.Pressure.Stable(ringValue.ID, 2.2, 2.6, 3*time.Second, 1500*time.Millisecond)
	if err != nil {
		return model.Permit{}, err
	}
	permit, err := r.Interlocks.EvaluatePressure(ringValue.ID, r.PressureState.Samples(ringValue.ID), window.Stable, 2)
	if err != nil {
		return model.Permit{}, err
	}
	if permit.Granted {
		if _, err := r.RingEvidence.ApplyPressurePermit(permit); err != nil {
			return model.Permit{}, err
		}
	}
	return permit, nil
}

func (r *Runtime) StartExcavation() (model.Ring, error) {
	ringValue := r.RingState.Current()
	pressurePermit, err := r.Interlocks.Require(ringValue.ID, "face-pressure")
	if err != nil {
		return model.Ring{}, err
	}
	permit, err := r.Interlocks.EvaluateAdvance(ringValue, r.Cutter.Equipment(), r.Conveyor.Equipment(), pressurePermit)
	if err != nil {
		return model.Ring{}, err
	}
	if err := interlock.RequireGranted(permit); err != nil {
		return model.Ring{}, err
	}
	if _, err := r.InterlockFlow.StartEvidence(ringValue); err != nil {
		return model.Ring{}, err
	}
	ringValue, err = r.Rings.StartExcavation()
	if err != nil {
		return model.Ring{}, err
	}
	// Reserve the return-slurry route before any pump group starts. The lease
	// arbitrates return-line capacity across concurrent operations; if the route
	// is not granted the advance must not start its pump group (cutter, conveyor,
	// advance ramp), otherwise the unapproved task would stack flow on the return
	// line and drive the return-slurry pressure over limit. Rolling the ring back
	// out of the excavating phase keeps the fence consistent with the stopped pump
	// group so a later retry begins from a prepared ring.
	lease, err := r.Slurry.ReserveReturnLine("advance:"+ringValue.ID, 60)
	if err != nil {
		if _, revertErr := r.Rings.StopExcavation(); revertErr != nil {
			return model.Ring{}, fmt.Errorf("return line lease denied: %w; ring revert failed: %v", err, revertErr)
		}
		return model.Ring{}, fmt.Errorf("return line lease denied: %w", err)
	}
	r.returnLease = lease
	if _, err := r.Cutter.Start(ringValue, 1.8, 640); err != nil {
		r.Slurry.ReleaseReturnLine(lease)
		r.returnLease = slurry.Lease{}
		if _, revertErr := r.Rings.StopExcavation(); revertErr != nil {
			return model.Ring{}, fmt.Errorf("cutter start failed: %w; ring revert failed: %v", err, revertErr)
		}
		return model.Ring{}, err
	}
	if _, err := r.Conveyor.Start(ringValue, 28); err != nil {
		r.Slurry.ReleaseReturnLine(lease)
		r.returnLease = slurry.Lease{}
		if _, revertErr := r.Rings.StopExcavation(); revertErr != nil {
			return model.Ring{}, fmt.Errorf("conveyor start failed: %w; ring revert failed: %v", err, revertErr)
		}
		return model.Ring{}, err
	}
	if err := r.Advance.Ramp(r.ctx, 1200); err != nil {
		r.Slurry.ReleaseReturnLine(lease)
		r.returnLease = slurry.Lease{}
		if _, revertErr := r.Rings.StopExcavation(); revertErr != nil {
			return model.Ring{}, fmt.Errorf("advance ramp failed: %w; ring revert failed: %v", err, revertErr)
		}
		return model.Ring{}, err
	}
	if !r.Advance.AwaitAtLeast(25, 250*time.Millisecond) {
		return model.Ring{}, errors.New("advance ramp did not start")
	}
	if err := r.JournalView.RecordRing(ringValue); err != nil {
		return model.Ring{}, err
	}
	return ringValue, nil
}

func (r *Runtime) SuspendExcavation() (model.Ring, error) {
	r.Advance.Suspend()
	r.RingEvidence.RevokePressurePermit()
	ringValue, err := r.Rings.StopExcavation()
	if err != nil {
		return model.Ring{}, err
	}
	if err := r.JournalView.RecordRing(ringValue); err != nil {
		return model.Ring{}, err
	}
	return ringValue, nil
}

func (r *Runtime) BeginAssembly() (model.Ring, error) {
	ringValue := r.RingState.Current()
	if ringValue.Phase == model.RingExcavating {
		var err error
		ringValue, err = r.SuspendExcavation()
		if err != nil {
			return model.Ring{}, err
		}
	}
	if _, err := r.Conveyor.Stop(ringValue); err != nil {
		return model.Ring{}, err
	}
	command, _, err := r.Cutter.Stop(ringValue)
	if err != nil {
		return model.Ring{}, err
	}
	if err := r.Cutter.RequireStopped(command); err != nil {
		return model.Ring{}, err
	}
	if err := r.Conveyor.AssemblyReadiness(ringValue, r.Cutter.Equipment()); err != nil {
		return model.Ring{}, err
	}
	if err := cutter.MergeEquipmentFailure(r.Cutter.Snapshot(), r.Conveyor.Equipment()); err != nil {
		return model.Ring{}, err
	}
	assemblyPermit := r.InterlockFlow.AssemblyEvidence(ringValue, r.Cutter.Equipment(), r.Conveyor.Equipment())
	if !assemblyPermit.Granted {
		return model.Ring{}, errors.New("assembly interlock denied")
	}
	if r.returnLease.ID != "" {
		r.Slurry.ReleaseReturnLine(r.returnLease)
		r.returnLease = slurry.Lease{}
	}
	ringValue, err = r.Rings.BeginAssembly()
	if err != nil {
		return model.Ring{}, err
	}
	return ringValue, r.JournalView.RecordRing(ringValue)
}
