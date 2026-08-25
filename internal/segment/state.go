package segment

import (
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

type LockProof struct {
	ID         string    `json:"id"`
	RingID     string    `json:"ring_id"`
	Generation int64     `json:"generation"`
	Position   int       `json:"position"`
	TorqueNM   float64   `json:"torque_nm"`
	Durable    bool      `json:"durable"`
	ObservedAt time.Time `json:"observed_at"`
}

type State struct {
	mu       sync.RWMutex
	proofs   map[string]map[int]LockProof
	required int
}

func NewState(required int) *State {
	return &State{proofs: map[string]map[int]LockProof{}, required: required}
}

func (s *State) Record(proof LockProof) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.proofs[proof.RingID] == nil {
		s.proofs[proof.RingID] = map[int]LockProof{}
	}
	s.proofs[proof.RingID][proof.Position] = proof
}

func (s *State) Proofs(ringID string) []LockProof {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]LockProof, 0, len(s.proofs[ringID]))
	for _, proof := range s.proofs[ringID] {
		values = append(values, proof)
	}
	sort.Slice(values, func(left, right int) bool { return values[left].Position < values[right].Position })
	return values
}

func (s *State) Complete(ringID string, generation int64) bool {
	proofs := s.Proofs(ringID)
	if len(proofs) != s.required {
		return false
	}
	for position, proof := range proofs {
		if proof.Position != position+1 || proof.Generation != generation || !proof.Durable || proof.TorqueNM <= 0 {
			return false
		}
	}
	return true
}

func (s *State) Required() int {
	return s.required
}

func (s *State) Equipment(ringID string, generation int64) model.EquipmentState {
	proofs := s.Proofs(ringID)
	complete := s.Complete(ringID, generation)
	mode := "assembling"
	if complete {
		mode = "locked"
	}
	return model.EquipmentState{Name: "segment-erector", RingID: ringID, Generation: generation, Mode: mode, Running: !complete && len(proofs) > 0, Healthy: true, Message: "segment lock proof collection active", UpdatedAt: time.Now().UTC()}
}

func (s *State) Clear(ringID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.proofs, ringID)
}
