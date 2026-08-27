package domain

import (
	"fmt"
	"math"
)

type ScenarioStatus string

const (
	ScenarioDraft    ScenarioStatus = "draft"
	ScenarioReady    ScenarioStatus = "ready"
	ScenarioRunning  ScenarioStatus = "running"
	ScenarioComplete ScenarioStatus = "complete"
	ScenarioRejected ScenarioStatus = "rejected"
)

type SourceConstraint struct {
	SourceID string  `json:"source_id"`
	Minimum  float64 `json:"minimum"`
	Maximum  float64 `json:"maximum"`
}

type MixingScenario struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	SampleID    string             `json:"sample_id"`
	PanelID     string             `json:"panel_id"`
	ModelID     string             `json:"model_id"`
	Constraints []SourceConstraint `json:"constraints"`
	Threshold   float64            `json:"threshold"`
	Status      ScenarioStatus     `json:"status"`
	Version     int                `json:"version"`
}

func ValidateScenario(scenario MixingScenario, sourceCount int) error {
	if scenario.ID == "" || scenario.Name == "" || scenario.SampleID == "" || scenario.PanelID == "" || scenario.ModelID == "" {
		return fmt.Errorf("scenario identity and references are required")
	}
	if len(scenario.Constraints) != sourceCount || sourceCount < 2 {
		return fmt.Errorf("one constraint is required for each of at least two sources")
	}
	totalMinimum := 0.0
	seen := map[string]bool{}
	for _, constraint := range scenario.Constraints {
		if constraint.SourceID == "" || seen[constraint.SourceID] || constraint.Minimum < 0 || constraint.Maximum <= constraint.Minimum || constraint.Maximum > 1 {
			return fmt.Errorf("source constraints are invalid")
		}
		seen[constraint.SourceID] = true
		totalMinimum += constraint.Minimum
	}
	if totalMinimum > 1+1e-9 || scenario.Threshold <= 0 {
		return fmt.Errorf("minimum contributions exceed one or threshold is invalid")
	}
	return nil
}

func (scenario *MixingScenario) Prepare() error {
	if scenario.Status != ScenarioDraft {
		return fmt.Errorf("scenario cannot be prepared from %s", scenario.Status)
	}
	scenario.Status = ScenarioReady
	scenario.Version++
	return nil
}

func (scenario *MixingScenario) Start() error {
	if scenario.Status != ScenarioReady {
		return fmt.Errorf("scenario is not ready for inversion")
	}
	scenario.Status = ScenarioRunning
	scenario.Version++
	return nil
}

func (scenario *MixingScenario) Finish(success bool) {
	if success {
		scenario.Status = ScenarioComplete
	} else {
		scenario.Status = ScenarioRejected
	}
	scenario.Version++
}

func CloneConstraints(constraints []SourceConstraint) []SourceConstraint {
	return append([]SourceConstraint(nil), constraints...)
}

func ConstraintSpan(constraints []SourceConstraint) float64 {
	span := 0.0
	for _, constraint := range constraints {
		span += math.Max(0, constraint.Maximum-constraint.Minimum)
	}
	return span
}
