package pressure

import (
	"errors"
	"math"
	"sort"
	"time"

	"github.com/wyw14/cry-135/internal/model"
)

type WindowResult struct {
	Stable      bool     `json:"stable"`
	Duration    float64  `json:"duration_seconds"`
	Minimum     float64  `json:"minimum_bar"`
	Maximum     float64  `json:"maximum_bar"`
	SourceIDs   []string `json:"source_ids"`
	SampleCount int      `json:"sample_count"`
}

func EvaluateWindow(samples []model.PressureSample, minimum, maximum float64, dwell, maximumGap time.Duration) (WindowResult, error) {
	if minimum >= maximum || dwell <= 0 || maximumGap <= 0 {
		return WindowResult{}, errors.New("invalid pressure window")
	}
	if len(samples) < 2 {
		return WindowResult{Minimum: minimum, Maximum: maximum, SampleCount: len(samples)}, nil
	}
	ordered := append([]model.PressureSample(nil), samples...)
	sort.Slice(ordered, func(left, right int) bool { return ordered[left].ObservedAt.Before(ordered[right].ObservedAt) })
	seen := map[string]struct{}{}
	start := ordered[0].ObservedAt
	previous := ordered[0].ObservedAt
	stable := true
	for _, sample := range ordered {
		if sample.ValueBar < minimum || sample.ValueBar > maximum || math.IsNaN(sample.ValueBar) {
			stable = false
		}
		if sample.ObservedAt.Sub(previous) > maximumGap {
			stable = false
		}
		seen[sample.SourceID] = struct{}{}
		previous = sample.ObservedAt
	}
	duration := ordered[len(ordered)-1].ObservedAt.Sub(start)
	stable = stable && duration >= dwell
	sources := make([]string, 0, len(seen))
	for sourceID := range seen {
		sources = append(sources, sourceID)
	}
	sort.Strings(sources)
	return WindowResult{Stable: stable, Duration: duration.Seconds(), Minimum: minimum, Maximum: maximum, SourceIDs: sources, SampleCount: len(ordered)}, nil
}

func IndependentSources(samples []model.PressureSample) []string {
	seen := map[string]struct{}{}
	for _, sample := range samples {
		seen[sample.SourceID] = struct{}{}
	}
	values := make([]string, 0, len(seen))
	for sourceID := range seen {
		values = append(values, sourceID)
	}
	sort.Strings(values)
	return values
}

func ConvertEarthPressure(sample model.PressureSample, factor float64) model.PressureSample {
	result := sample
	result.Kind = "converted-earth-pressure"
	result.ValueBar = sample.ValueBar * factor
	return result
}
