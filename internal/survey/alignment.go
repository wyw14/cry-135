package survey

import (
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
)

type Alignment struct {
	RingID       string  `json:"ring_id"`
	Revision     string  `json:"revision"`
	SampleCount  int     `json:"sample_count"`
	HorizontalMM float64 `json:"horizontal_mm"`
	VerticalMM   float64 `json:"vertical_mm"`
	RollMRad     float64 `json:"roll_mrad"`
	Stable       bool    `json:"stable"`
}

type AlignmentService struct {
	state *State
}

func NewAlignmentService(state *State) *AlignmentService {
	return &AlignmentService{state: state}
}

func (s *AlignmentService) Revise(ringID string) string {
	revision := uuid.NewString()
	s.state.SetRevision(ringID, revision)
	return revision
}

func (s *AlignmentService) Observe(ringID, revision, station string, horizontal, vertical, roll float64, observedAt time.Time) (Measurement, error) {
	if ringID == "" || revision == "" || station == "" {
		return Measurement{}, errors.New("survey measurement identity is incomplete")
	}
	if revision != s.state.Revision(ringID) {
		return Measurement{}, errors.New("survey measurement revision is stale")
	}
	if observedAt.IsZero() {
		observedAt = time.Now().UTC()
	}
	value := Measurement{ID: uuid.NewString(), RingID: ringID, Revision: revision, Station: station, Horizontal: horizontal, Vertical: vertical, Roll: roll, ObservedAt: observedAt}
	s.state.Add(value)
	return value, nil
}

func (s *AlignmentService) Evaluate(ringID string, tolerance float64, minimumSamples int) Alignment {
	revision := s.state.Revision(ringID)
	values := s.state.Measurements(ringID, revision)
	result := Alignment{RingID: ringID, Revision: revision, SampleCount: len(values)}
	if len(values) == 0 {
		return result
	}
	for _, value := range values {
		result.HorizontalMM += value.Horizontal
		result.VerticalMM += value.Vertical
		result.RollMRad += value.Roll
	}
	result.HorizontalMM /= float64(len(values))
	result.VerticalMM /= float64(len(values))
	result.RollMRad /= float64(len(values))
	result.Stable = len(values) >= minimumSamples && math.Abs(result.HorizontalMM) <= tolerance && math.Abs(result.VerticalMM) <= tolerance && math.Abs(result.RollMRad) <= tolerance
	return result
}

func (s *AlignmentService) Equipment(ringID string) interface{} {
	return s.state.Equipment(ringID)
}
