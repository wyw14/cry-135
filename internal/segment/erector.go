package segment

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Erector struct {
	state *State
}

func NewErector(state *State) *Erector {
	return &Erector{state: state}
}

func (e *Erector) Lock(ringID string, generation int64, position int, torque float64, durable bool) (LockProof, error) {
	if ringID == "" || generation <= 0 {
		return LockProof{}, errors.New("segment lock ring fence is incomplete")
	}
	if position <= 0 || position > e.state.Required() {
		return LockProof{}, errors.New("segment position is outside the current ring")
	}
	if torque <= 0 {
		return LockProof{}, errors.New("segment lock torque is invalid")
	}
	proof := LockProof{ID: uuid.NewString(), RingID: ringID, Generation: generation, Position: position, TorqueNM: torque, Durable: durable, ObservedAt: time.Now().UTC()}
	e.state.Record(proof)
	return proof, nil
}

func (e *Erector) Complete(ringID string, generation int64) bool {
	return e.state.Complete(ringID, generation)
}

func (e *Erector) Pending(ringID string) []int {
	seen := map[int]struct{}{}
	for _, proof := range e.state.Proofs(ringID) {
		seen[proof.Position] = struct{}{}
	}
	values := make([]int, 0)
	for position := 1; position <= e.state.Required(); position++ {
		if _, ok := seen[position]; !ok {
			values = append(values, position)
		}
	}
	return values
}

func (e *Erector) Reset(ringID string) {
	e.state.Clear(ringID)
}
