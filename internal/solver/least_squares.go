package solver

import (
	"fmt"
	"math"

	"isotope-mixing-inversion-yq/internal/domain"
)

type Input struct {
	Panel       domain.TracerPanel
	Sample      domain.MixtureSample
	Model       domain.FractionationModel
	Scenario    domain.MixingScenario
	Tolerance   float64
	Iterations  int
	Uncertainty int
}

type SolveData struct {
	Weights    []float64
	Residual   float64
	Iterations int
	Rank       int
	Condition  float64
}

func Solve(input Input, resultID, createdAt string) (domain.InversionResult, error) {
	if input.Tolerance <= 0 {
		input.Tolerance = 0.0001
	}
	if input.Iterations < 20 {
		input.Iterations = 20
	}
	if input.Uncertainty < 8 {
		input.Uncertainty = 8
	}
	if !input.Model.Supports(input.Sample.Medium, input.Sample.Temperature, input.Panel.Elements) {
		return domain.InversionResult{}, fmt.Errorf("fractionation model does not support sample medium, temperature, or tracers")
	}
	set, err := BuildConstraints(input.Panel, input.Scenario)
	if err != nil {
		return domain.InversionResult{}, err
	}
	adjusted := domain.AdjustedObservation(input.Sample.Observed, input.Model, input.Sample.Temperature)
	data, err := BoundedLeastSquares(input.Panel, adjusted, set, input.Iterations, input.Tolerance)
	if err != nil {
		return domain.InversionResult{}, err
	}
	intervals := PropagateUncertainty(input.Panel, adjusted, input.Sample.Uncertainty, set, data, input.Uncertainty, input.Tolerance)
	contributions := make([]domain.Contribution, len(data.Weights))
	for index, weight := range data.Weights {
		contributions[index] = domain.Contribution{SourceID: set.SourceIDs[index], Proportion: weight, Lower: intervals[index][0], Upper: intervals[index][1]}
	}
	diagnostics := BuildDiagnostics(input.Panel, adjusted, set, data, contributions, input.Scenario.Threshold)
	result := domain.InversionResult{ID: resultID, ScenarioID: input.Scenario.ID, SampleID: input.Sample.ID, ModelID: input.Model.ID, InputVersion: input.Sample.Version, Contributions: contributions, Diagnostics: diagnostics, Status: domain.ResultDraft, Version: 1, CreatedAt: createdAt}
	if err := domain.ValidateContributions(result.Contributions, input.Tolerance); err != nil {
		return domain.InversionResult{}, err
	}
	result.MarkForReview()
	return result, nil
}

func BoundedLeastSquares(panel domain.TracerPanel, observed map[string]float64, set ConstraintSet, iterations int, tolerance float64) (SolveData, error) {
	if len(panel.Elements) == 0 || len(set.SourceIDs) == 0 {
		return SolveData{}, fmt.Errorf("solver input is empty")
	}
	sources := panel.SourceIndex()
	weights := InitialWeights(set)
	previous := math.Inf(1)
	completed := 0
	for step := 0; step < iterations; step++ {
		for sourceIndex, sourceID := range set.SourceIDs {
			gradient := 0.0
			for _, element := range panel.Elements {
				errorValue := PredictedValue(panel, sources, set, weights, element) - observed[element]
				gradient += 2 * errorValue * sources[sourceID].Values[element]
			}
			candidate := weights[sourceIndex] - gradient*0.015
			weights[sourceIndex] = AdjustBounds(set, sourceIndex, candidate)
			weights = NormalizeWeights(weights, set)
		}
		residual := Residual(panel, sources, set, weights, observed)
		completed = step + 1
		if math.Abs(previous-residual) <= tolerance {
			break
		}
		previous = residual
	}
	residual := Residual(panel, sources, set, weights, observed)
	return SolveData{Weights: weights, Residual: residual, Iterations: completed, Rank: set.Rank, Condition: ConditionEstimate(panel, set)}, nil
}

func PredictedValue(panel domain.TracerPanel, sources map[string]domain.SourceSignature, set ConstraintSet, weights []float64, element string) float64 {
	value := 0.0
	for index, sourceID := range set.SourceIDs {
		value += weights[index] * sources[sourceID].Values[element]
	}
	return value
}

func Residual(panel domain.TracerPanel, sources map[string]domain.SourceSignature, set ConstraintSet, weights []float64, observed map[string]float64) float64 {
	total := 0.0
	for _, element := range panel.Elements {
		difference := PredictedValue(panel, sources, set, weights, element) - observed[element]
		total += difference * difference
	}
	return math.Sqrt(total / float64(len(panel.Elements)))
}

func ConditionEstimate(panel domain.TracerPanel, set ConstraintSet) float64 {
	if len(panel.Elements) == 0 || set.Span == 0 {
		return math.Inf(1)
	}
	return float64(len(set.SourceIDs)) / (float64(set.Rank) * set.Span)
}
