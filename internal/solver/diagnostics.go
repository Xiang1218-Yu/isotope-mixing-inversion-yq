package solver

import (
	"math"

	"isotope-mixing-inversion-yq/internal/domain"
)

func BuildDiagnostics(panel domain.TracerPanel, observed map[string]float64, set ConstraintSet, data SolveData, contributions []domain.Contribution, threshold float64) domain.Diagnostics {
	span := 0.0
	for _, item := range contributions {
		span += item.Upper - item.Lower
	}
	identifiable := data.Rank >= len(set.SourceIDs)-1 && data.Condition < 100000 && span < 1.2
	return domain.Diagnostics{Residual: data.Residual, Rank: data.Rank, Condition: data.Condition, Identifiable: identifiable, CrossesThreshold: domain.ResultThresholdCrossed(contributions, threshold), Iterations: data.Iterations}
}

func CompareModels(results []domain.InversionResult) map[string]float64 {
	comparison := map[string]float64{}
	for _, result := range results {
		comparison[result.ModelID] = result.Diagnostics.Residual
	}
	return comparison
}

func ResidualBand(result domain.InversionResult) string {
	if result.Diagnostics.Residual < 0.02 {
		return "tight"
	}
	if result.Diagnostics.Residual < 0.08 {
		return "moderate"
	}
	return "wide"
}

func InformationScore(result domain.InversionResult) float64 {
	condition := result.Diagnostics.Condition
	if math.IsInf(condition, 1) || condition <= 0 {
		return 0
	}
	score := float64(result.Diagnostics.Rank) / condition
	if !result.Diagnostics.Identifiable {
		score *= 0.25
	}
	return math.Max(0, math.Min(1, score))
}
