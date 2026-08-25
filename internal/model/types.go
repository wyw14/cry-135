package model

import "time"

type RingPhase string

const (
	RingPrepared   RingPhase = "prepared"
	RingExcavating RingPhase = "excavating"
	RingStopped    RingPhase = "stopped"
	RingAssembling RingPhase = "assembling"
	RingGrouting   RingPhase = "grouting"
	RingSurveyed   RingPhase = "surveyed"
	RingComplete   RingPhase = "complete"
)

type Ring struct {
	ID             string    `json:"id"`
	Number         int       `json:"number"`
	Phase          RingPhase `json:"phase"`
	Stroke         int64     `json:"stroke"`
	CommandEpoch   int64     `json:"command_epoch"`
	Owner          string    `json:"owner"`
	PressurePermit bool      `json:"pressure_permit"`
	SegmentLocked  bool      `json:"segment_locked"`
	GroutDurable   bool      `json:"grout_durable"`
	SurveyRevision string    `json:"survey_revision"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type EquipmentState struct {
	Name       string    `json:"name"`
	RingID     string    `json:"ring_id"`
	Generation int64     `json:"generation"`
	Mode       string    `json:"mode"`
	Running    bool      `json:"running"`
	Healthy    bool      `json:"healthy"`
	Message    string    `json:"message"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type PressureSample struct {
	ID         string    `json:"id"`
	RingID     string    `json:"ring_id"`
	SourceID   string    `json:"source_id"`
	Kind       string    `json:"kind"`
	ValueBar   float64   `json:"value_bar"`
	Revision   string    `json:"revision"`
	ObservedAt time.Time `json:"observed_at"`
}

type Permit struct {
	ID        string    `json:"id"`
	RingID    string    `json:"ring_id"`
	Kind      string    `json:"kind"`
	Granted   bool      `json:"granted"`
	Reasons   []string  `json:"reasons"`
	Evidence  []string  `json:"evidence"`
	CreatedAt time.Time `json:"created_at"`
}
