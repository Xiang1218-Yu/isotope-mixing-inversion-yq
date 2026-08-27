package domain

import (
	"fmt"
	"strings"
)

type SampleStatus string

const (
	SampleDraft    SampleStatus = "draft"
	SampleBound    SampleStatus = "run_bound"
	SampleEligible SampleStatus = "eligible"
	SampleBlocked  SampleStatus = "blocked"
)

type MixtureSample struct {
	ID          string             `json:"id"`
	PanelID     string             `json:"panel_id"`
	Name        string             `json:"name"`
	Medium      string             `json:"medium"`
	Temperature float64            `json:"temperature"`
	Observed    map[string]float64 `json:"observed"`
	Uncertainty map[string]float64 `json:"uncertainty"`
	RunID       string             `json:"run_id"`
	Status      SampleStatus       `json:"status"`
	Version     int                `json:"version"`
	CreatedAt   string             `json:"created_at"`
}

func NewSample(id, panelID, name, medium string, temperature float64, observed, uncertainty map[string]float64) MixtureSample {
	return MixtureSample{ID: id, PanelID: panelID, Name: name, Medium: medium, Temperature: temperature, Observed: cloneFloats(observed), Uncertainty: cloneFloats(uncertainty), Status: SampleDraft, Version: 1}
}

func ValidateSample(sample MixtureSample, elements []string) error {
	if strings.TrimSpace(sample.ID) == "" || strings.TrimSpace(sample.PanelID) == "" || strings.TrimSpace(sample.Name) == "" {
		return fmt.Errorf("sample identity is required")
	}
	if strings.TrimSpace(sample.Medium) == "" || sample.Temperature < -80 || sample.Temperature > 180 {
		return fmt.Errorf("sample medium or temperature is invalid")
	}
	for _, element := range elements {
		if _, ok := sample.Observed[element]; !ok {
			return fmt.Errorf("sample misses observed tracer %s", element)
		}
		if sample.Uncertainty[element] <= 0 {
			return fmt.Errorf("sample uncertainty for %s must be positive", element)
		}
	}
	return nil
}

func (sample *MixtureSample) BindRun(runID string) error {
	if sample.Status != SampleDraft || strings.TrimSpace(runID) == "" {
		return fmt.Errorf("sample cannot bind another run")
	}
	sample.RunID = runID
	sample.Status = SampleBound
	sample.Version++
	return nil
}

func (sample *MixtureSample) SetEligibility(eligible bool) error {
	if sample.Status != SampleBound && sample.Status != SampleBlocked {
		return fmt.Errorf("sample is not waiting for quality control")
	}
	if eligible {
		sample.Status = SampleEligible
	} else {
		sample.Status = SampleBlocked
	}
	sample.Version++
	return nil
}

func CloneSample(sample MixtureSample) MixtureSample {
	copySample := sample
	copySample.Observed = cloneFloats(sample.Observed)
	copySample.Uncertainty = cloneFloats(sample.Uncertainty)
	return copySample
}

func cloneFloats(values map[string]float64) map[string]float64 {
	result := make(map[string]float64, len(values))
	for key, value := range values {
		result[key] = value
	}
	return result
}
