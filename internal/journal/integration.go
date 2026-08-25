package journal

import (
	"errors"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

type Integration struct {
	store  *Store
	replay *Replay
}

func NewIntegration(store *Store) *Integration {
	return &Integration{store: store, replay: NewReplay(store)}
}

func (i *Integration) RecordRing(value model.Ring) error {
	_, err := i.store.Append("ring-state", value.ID, value)
	return err
}

func (i *Integration) RecoverLatestRing() (model.Ring, error) {
	events := i.store.state.Events(0)
	for index := len(events) - 1; index >= 0; index-- {
		if events[index].Kind != "ring-state" {
			continue
		}
		return Decode[model.Ring](events[index])
	}
	return model.Ring{}, errors.New("ring recovery event is unavailable")
}

func (i *Integration) RecordIncident(value model.Incident) error {
	_, err := i.store.Append("incident", value.RingID, value)
	return err
}

func (i *Integration) Incidents(ringID string) []model.Incident {
	values := make([]model.Incident, 0)
	for _, event := range i.store.state.Events(0) {
		if event.Kind != "incident" || event.RingID != ringID {
			continue
		}
		value, err := Decode[model.Incident](event)
		if err == nil {
			values = append(values, value)
		}
	}
	return values
}

func (i *Integration) Healthy() model.EquipmentState {
	return model.EquipmentState{Name: "event-journal", Mode: "durable", Running: true, Healthy: i.store.Durable() || i.store.state.Count() == 0, Message: "event replay ready", UpdatedAt: time.Now().UTC()}
}

func (i *Integration) Replay() *Replay {
	return i.replay
}
