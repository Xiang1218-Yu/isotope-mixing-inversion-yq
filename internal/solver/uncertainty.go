package solver

import (
	"math"

	"isotope-mixing-inversion-yq/internal/domain"
)

func PropagateUncertainty(panel domain.TracerPanel, observed, uncertainty map[string]float64, set ConstraintSet, base SolveData, runs int, tolerance float64) [][2]float64 {
	limits := make([][2]float64, len(base.Weights))
	for index, weight := range base.Weights {
		limits[index] = [2]float64{weight, weight}
	}
	if runs < 2 {
		return limits
	}
	sources := panel.SourceIndex()
	for run := 0; run < runs; run++ {
		perturbed := map[string]float64{}
		for element, value := range observed {
			spread := uncertainty[element]
			direction := math.Sin(float64((run + 1) * (len(element) + 3)))
			perturbed[element] = value + spread*direction*0.7
		}
		data, err := BoundedLeastSquares(panel, perturbed, set, 50, tolerance*2)
		if err != nil {
			continue
		}
		for index, value := range data.Weights {
			if value < limits[index][0] {
				limits[index][0] = value
			}
			if value > limits[index][1] {
				limits[index][1] = value
			}
		}
	}
	for index := range limits {
		width := limits[index][1] - limits[index][0]
		if width < 0.0005 {
			width = 0.0005
		}
		limits[index][0] = math.Max(0, limits[index][0]-width*0.15)
		limits[index][1] = math.Min(1, limits[index][1]+width*0.15)
	}
	_ = sources
	return limits
}

func WeightedError(uncertainty map[string]float64, elements []string) float64 {
	if len(elements) == 0 {
		return 0
	}
	total := 0.0
	for _, element := range elements {
		value := uncertainty[element]
		total += value * value
	}
	return math.Sqrt(total / float64(len(elements)))
}

func IntervalWidth(interval [2]float64) float64 {
	return math.Max(0, interval[1]-interval[0])
}
