package cutter

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-135/internal/model"
)

type StopProofs struct {
	mu    sync.RWMutex
	proof map[string]model.Acknowledgement
}

func NewStopProofs() *StopProofs {
	return &StopProofs{proof: map[string]model.Acknowledgement{}}
}

func proofKey(ringID, commandID string, generation int64) string {
	return ringID + ":" + commandID + ":" + string(rune(generation))
}

func (p *StopProofs) Record(ack model.Acknowledgement) error {
	if ack.RingID == "" || ack.CommandID == "" || ack.Generation <= 0 || ack.Status != "zero-speed" {
		return errors.New("invalid cutter stop acknowledgement")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.proof[proofKey(ack.RingID, ack.CommandID, ack.Generation)] = ack
	return nil
}

func (p *StopProofs) Confirmed(command model.Command) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	_, ok := p.proof[proofKey(command.RingID, command.ID, command.Generation)]
	return ok
}

func (p *StopProofs) Get(command model.Command) (model.Acknowledgement, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	value, ok := p.proof[proofKey(command.RingID, command.ID, command.Generation)]
	return value, ok
}

func (p *StopProofs) Count() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.proof)
}
