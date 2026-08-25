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

	// Stability is judged on the most recent contiguous run: a chain of samples
	// joined by gaps no larger than maximumGap. A sampling gap larger than
	// maximumGap breaks the trend, so the run before the gap cannot be stitched
	// to the run after it. A single in-range value resuming after an outage
	// therefore has to be rebuilt into a fresh contiguous window that again
	// spans dwell before stability can be granted — the gap must interrupt the
	// continuous-stable determination rather than being bridged by the
	// first-to-last span.
	runStart := 0
	for index := len(ordered) - 1; index > 0; index-- {
		if ordered[index].ObservedAt.Sub(ordered[index-1].ObservedAt) > maximumGap {
			runStart = index
			break
		}
	}
	run := ordered[runStart:]

	inRange := true
	for _, sample := range run {
		if sample.ValueBar < minimum || sample.ValueBar > maximum || math.IsNaN(sample.ValueBar) {
			inRange = false
			break
		}
	}
	duration := run[len(run)-1].ObservedAt.Sub(run[0].ObservedAt)
	stable := inRange && duration >= dwell

	seen := map[string]struct{}{}
	for _, sample := range ordered {
		seen[sample.SourceID] = struct{}{}
	}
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
