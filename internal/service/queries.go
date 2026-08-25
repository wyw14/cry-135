package service

import (
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-135/internal/model"
)

func (r *Runtime) Operations() []model.Operation {
	return r.RingState.Operations()
}

func (r *Runtime) Equipment() []model.EquipmentState {
	ringValue := r.RingState.Current()
	return model.CopyEquipment([]model.EquipmentState{
		r.Advance.Equipment(),
		r.SlurryState.Equipment(),
		r.Pressure.Equipment(ringValue.ID),
		r.Cutter.Equipment(),
		r.Conveyor.Equipment(),
		r.Segments.Equipment(ringValue),
		r.Grout.Equipment(ringValue.ID),
		r.Survey.Equipment(ringValue.ID),
		r.Interlocks.Equipment(ringValue.ID),
		r.JournalView.Healthy(),
	})
}

func (r *Runtime) Permits() []model.Permit {
	return r.Interlocks.Permits(r.RingState.Current().ID)
}

func (r *Runtime) Incidents() []model.Incident {
	r.mu.RLock()
	defer r.mu.RUnlock()
	values := model.CopyIncidents(r.incidents)
	for _, value := range r.JournalView.Incidents(r.RingState.Current().ID) {
		found := false
		for _, current := range values {
			if current.ID == value.ID {
				found = true
				break
			}
		}
		if !found {
			values = append(values, value)
		}
	}
	return values
}

func (r *Runtime) RecordIncident(component, severity, message string) model.Incident {
	value := model.Incident{ID: uuid.NewString(), RingID: r.RingState.Current().ID, Component: component, Severity: severity, Message: message, OccurredAt: time.Now().UTC()}
	r.mu.Lock()
	r.incidents = append(r.incidents, value)
	r.mu.Unlock()
	_ = r.JournalView.RecordIncident(value)
	return value
}

func (r *Runtime) ResolveIncident(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for index := range r.incidents {
		if r.incidents[index].ID == id {
			r.incidents[index].Resolved = true
			return true
		}
	}
	return false
}

func (r *Runtime) Dashboard() model.Dashboard {
	return model.Dashboard{Ring: r.RingState.Current(), Operations: r.Operations(), Equipment: r.Equipment(), Permits: r.Permits(), Incidents: r.Incidents(), UpdatedAt: time.Now().UTC()}
}

func (r *Runtime) Health() map[string]any {
	ringID := r.RingState.Current().ID
	used, capacity, leases := r.Slurry.Capacity()
	return map[string]any{"status": "ok", "started_at": r.startedAt, "ring": r.RingState.Current(), "journal_events": r.Journal.State().Count(), "journal_directory": r.Journal.Directory(), "equipment_count": len(r.Equipment()), "pressure_sources": r.Pressure.IndependentSourceCount(ringID), "permit_sources": r.PressurePermits.Sources(ringID), "grout_batches": len(r.Grout.Batches()), "return_line_used": used, "return_line_capacity": capacity, "return_line_available": r.Slurry.Available(), "return_line_leases": leases}
}
