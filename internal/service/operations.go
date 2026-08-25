package service

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-135/internal/model"
)

func (r *Runtime) LockAllSegments(torque float64) (model.Ring, error) {
	ringValue := r.RingState.Current()
	if ringValue.Phase != model.RingAssembling {
		return model.Ring{}, errors.New("ring is not assembling")
	}
	for _, position := range r.Segments.Pending(ringValue.ID) {
		if _, err := r.Segments.LockPosition(ringValue, position, torque); err != nil {
			return model.Ring{}, err
		}
		ringValue = r.RingState.Current()
	}
	if err := r.Segments.RequireComplete(ringValue); err != nil {
		return model.Ring{}, err
	}
	ringValue, err := r.Rings.BeginGrouting()
	if err != nil {
		return model.Ring{}, err
	}
	return ringValue, r.JournalView.RecordRing(ringValue)
}

func (r *Runtime) CompleteGrouting(target float64) (model.Ring, error) {
	ringValue := r.RingState.Current()
	if _, err := r.Grout.Complete(ringValue, target, target/4, 4.8); err != nil {
		return model.Ring{}, err
	}
	if err := r.Grout.RequireComplete(r.RingState.Current()); err != nil {
		return model.Ring{}, err
	}
	return r.RingState.Current(), nil
}

func (r *Runtime) CompleteSurvey() (model.Ring, error) {
	ringValue := r.RingState.Current()
	stations := []struct {
		name       string
		horizontal float64
		vertical   float64
		roll       float64
	}{{"s1", 1.0, -0.5, 0.2}, {"s2", 0.5, 0.1, -0.1}, {"s3", -0.2, 0.3, 0.1}}
	for _, station := range stations {
		if _, err := r.Survey.Sample(ringValue.ID, station.name, station.horizontal, station.vertical, station.roll); err != nil {
			return model.Ring{}, err
		}
	}
	if _, err := r.Survey.RequireStable(ringValue.ID, 2, 3); err != nil {
		return model.Ring{}, err
	}
	ringValue, err := r.Rings.MarkSurveyed()
	if err != nil {
		return model.Ring{}, err
	}
	return ringValue, r.JournalView.RecordRing(ringValue)
}

func (r *Runtime) CompleteRing() (model.Ring, error) {
	ringValue, err := r.Rings.Complete()
	if err != nil {
		return model.Ring{}, err
	}
	if err := r.JournalView.RecordRing(ringValue); err != nil {
		return model.Ring{}, err
	}
	if _, err := ExportRuntime(r); err != nil {
		return model.Ring{}, err
	}
	return ringValue, nil
}

func (r *Runtime) RunDemonstration(number int) (model.Ring, error) {
	steps := []func() error{
		func() error { _, err := r.PrepareRing(number); return err },
		func() error { _, err := r.StabilizePressure(); return err },
		func() error { _, err := r.StartExcavation(); return err },
		func() error { _, err := r.BeginAssembly(); return err },
		func() error { _, err := r.LockAllSegments(320); return err },
		func() error { _, err := r.CompleteGrouting(8); return err },
		func() error { _, err := r.CompleteSurvey(); return err },
		func() error { _, err := r.CompleteRing(); return err },
	}
	for index, step := range steps {
		if err := step(); err != nil {
			r.RecordIncident("service", "critical", fmt.Sprintf("demonstration step %d failed: %v", index+1, err))
			return model.Ring{}, err
		}
	}
	return r.RingState.Current(), nil
}
