package model

import "time"

type Incident struct {
	ID         string    `json:"id"`
	RingID     string    `json:"ring_id"`
	Component  string    `json:"component"`
	Severity   string    `json:"severity"`
	Message    string    `json:"message"`
	Resolved   bool      `json:"resolved"`
	OccurredAt time.Time `json:"occurred_at"`
}

type Dashboard struct {
	Ring       Ring             `json:"ring"`
	Operations []Operation      `json:"operations"`
	Equipment  []EquipmentState `json:"equipment"`
	Permits    []Permit         `json:"permits"`
	Incidents  []Incident       `json:"incidents"`
	UpdatedAt  time.Time        `json:"updated_at"`
}

func CopyStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	result := make([]string, len(values))
	copy(result, values)
	return result
}

func CopyOperations(values []Operation) []Operation {
	result := make([]Operation, len(values))
	copy(result, values)
	return result
}

func CopyEquipment(values []EquipmentState) []EquipmentState {
	result := make([]EquipmentState, len(values))
	copy(result, values)
	return result
}

func CopyPermits(values []Permit) []Permit {
	result := make([]Permit, len(values))
	for index, value := range values {
		value.Reasons = CopyStrings(value.Reasons)
		value.Evidence = CopyStrings(value.Evidence)
		result[index] = value
	}
	return result
}

func CopyIncidents(values []Incident) []Incident {
	result := make([]Incident, len(values))
	copy(result, values)
	return result
}

func LatestOperation(values []Operation) (Operation, bool) {
	if len(values) == 0 {
		return Operation{}, false
	}
	latest := values[0]
	for _, value := range values[1:] {
		if value.UpdatedAt.After(latest.UpdatedAt) {
			latest = value
		}
	}
	return latest, true
}
