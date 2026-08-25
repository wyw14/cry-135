package model

import (
	"time"

	"github.com/google/uuid"
)

type Command struct {
	ID         string         `json:"id"`
	Operation  string         `json:"operation"`
	RingID     string         `json:"ring_id"`
	Generation int64          `json:"generation"`
	Epoch      int64          `json:"epoch"`
	Payload    map[string]any `json:"payload"`
	IssuedAt   time.Time      `json:"issued_at"`
}

func NewCommand(operation, ringID string, generation, epoch int64) Command {
	return Command{
		ID:         uuid.NewString(),
		Operation:  operation,
		RingID:     ringID,
		Generation: generation,
		Epoch:      epoch,
		Payload:    map[string]any{},
		IssuedAt:   time.Now().UTC(),
	}
}

type Acknowledgement struct {
	ID         string    `json:"id"`
	CommandID  string    `json:"command_id"`
	RingID     string    `json:"ring_id"`
	Generation int64     `json:"generation"`
	Position   int       `json:"position"`
	Status     string    `json:"status"`
	Message    string    `json:"message"`
	ObservedAt time.Time `json:"observed_at"`
}

func NewAcknowledgement(command Command, position int, status, message string) Acknowledgement {
	return Acknowledgement{
		ID:         uuid.NewString(),
		CommandID:  command.ID,
		RingID:     command.RingID,
		Generation: command.Generation,
		Position:   position,
		Status:     status,
		Message:    message,
		ObservedAt: time.Now().UTC(),
	}
}

type Operation struct {
	ID         string    `json:"id"`
	RingID     string    `json:"ring_id"`
	Kind       string    `json:"kind"`
	Status     string    `json:"status"`
	Summary    string    `json:"summary"`
	Generation int64     `json:"generation"`
	StartedAt  time.Time `json:"started_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func NewOperation(ringID, kind string, generation int64) Operation {
	now := time.Now().UTC()
	return Operation{ID: uuid.NewString(), RingID: ringID, Kind: kind, Status: "running", Generation: generation, StartedAt: now, UpdatedAt: now}
}
