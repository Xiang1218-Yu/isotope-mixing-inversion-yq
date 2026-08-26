package domain

import (
	"fmt"
	"strings"
)

type FractionationModel struct {
	ID             string             `json:"id"`
	Name           string             `json:"name"`
	Media          []string           `json:"media"`
	MinTemperature float64            `json:"min_temperature"`
	MaxTemperature float64            `json:"max_temperature"`
	Factors        map[string]float64 `json:"factors"`
	Version        int                `json:"version"`
}

func ValidateFractionation(model FractionationModel, elements []string) error {
	if strings.TrimSpace(model.ID) == "" || strings.TrimSpace(model.Name) == "" || len(model.Media) == 0 {
		return fmt.Errorf("fractionation model identity and media are required")
	}
	if model.MinTemperature >= model.MaxTemperature {
		return fmt.Errorf("fractionation temperature range is invalid")
	}
	for _, element := range elements {
		factor, ok := model.Factors[element]
		if !ok || factor <= 0 {
			return fmt.Errorf("fractionation factor for %s must be positive", element)
		}
	}
	return nil
}

func (model FractionationModel) Supports(medium string, temperature float64, elements []string) bool {
	mediaMatch := false
	for _, candidate := range model.Media {
		if strings.EqualFold(candidate, medium) {
			mediaMatch = true
			break
		}
	}
	if !mediaMatch || temperature < model.MinTemperature || temperature > model.MaxTemperature {
		return false
	}
	for _, element := range elements {
		if model.Factors[element] <= 0 {
			return false
		}
	}
	return true
}

func AdjustedObservation(values map[string]float64, model FractionationModel, temperature float64) map[string]float64 {
	result := map[string]float64{}
	for element, value := range values {
		factor := model.Factors[element]
		if factor == 0 {
			factor = 1
		}
		temperatureScale := 1 + (temperature-20)/10000
		result[element] = value / factor * temperatureScale
	}
	return result
}
