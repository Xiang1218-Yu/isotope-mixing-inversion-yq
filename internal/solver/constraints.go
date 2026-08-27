package solver

import (
	"fmt"
	"math"

	"isotope-mixing-inversion-yq/internal/domain"
)

type ConstraintSet struct {
	SourceIDs []string
	Minimum   []float64
	Maximum   []float64
	Span      float64
	Rank      int
}

func BuildConstraints(panel domain.TracerPanel, scenario domain.MixingScenario) (ConstraintSet, error) {
	if len(panel.Sources) < 2 {
		return ConstraintSet{}, fmt.Errorf("at least two source signatures are needed")
	}
	if err := domain.ValidateScenario(scenario, len(panel.Sources)); err != nil {
		return ConstraintSet{}, err
	}
	known := panel.SourceIndex()
	set := ConstraintSet{SourceIDs: make([]string, 0, len(scenario.Constraints)), Minimum: make([]float64, 0, len(scenario.Constraints)), Maximum: make([]float64, 0, len(scenario.Constraints)), Rank: len(panel.Elements)}
	for _, constraint := range scenario.Constraints {
		if _, ok := known[constraint.SourceID]; !ok {
			return ConstraintSet{}, fmt.Errorf("constraint references unknown source %s", constraint.SourceID)
		}
		set.SourceIDs = append(set.SourceIDs, constraint.SourceID)
		set.Minimum = append(set.Minimum, constraint.Minimum)
		set.Maximum = append(set.Maximum, constraint.Maximum)
		set.Span += constraint.Maximum - constraint.Minimum
	}
	if set.Span <= 0 || set.Rank < len(set.SourceIDs)-1 {
		return ConstraintSet{SourceIDs: set.SourceIDs, Minimum: set.Minimum, Maximum: set.Maximum, Span: set.Span, Rank: set.Rank}, domain.JoinRule(domain.ErrUnidentifiable, "tracer rank cannot distinguish all source contributions")
	}
	return set, nil
}

func InitialWeights(set ConstraintSet) []float64 {
	if len(set.SourceIDs) == 0 {
		return nil
	}
	weights := make([]float64, len(set.SourceIDs))
	remaining := 1.0
	for index := range weights {
		weights[index] = set.Minimum[index]
		remaining -= weights[index]
	}
	if remaining < 0 {
		remaining = 0
	}
	for index := range weights {
		share := remaining / float64(len(weights))
		weights[index] = math.Min(set.Maximum[index], weights[index]+share)
	}
	return NormalizeWeights(weights, set)
}

func NormalizeWeights(weights []float64, set ConstraintSet) []float64 {
	result := append([]float64(nil), weights...)
	for index := range result {
		if result[index] < set.Minimum[index] {
			result[index] = set.Minimum[index]
		}
		if result[index] > set.Maximum[index] {
			result[index] = set.Maximum[index]
		}
	}
	total := 0.0
	for _, value := range result {
		total += value
	}
	delta := 1 - total
	for step := 0; math.Abs(delta) > 0.0000001 && step < len(result)*4; step++ {
		for index := range result {
			if delta > 0 {
				room := set.Maximum[index] - result[index]
				change := math.Min(room, delta)
				result[index] += change
				delta -= change
			} else {
				room := result[index] - set.Minimum[index]
				change := math.Min(room, -delta)
				result[index] -= change
				delta += change
			}
		}
	}
	return result
}

func AdjustBounds(set ConstraintSet, index int, value float64) float64 {
	if index < 0 || index >= len(set.SourceIDs) {
		return value
	}
	if value < set.Minimum[index] {
		return set.Minimum[index]
	}
	if value > set.Maximum[index] {
		return set.Maximum[index]
	}
	return value
}
