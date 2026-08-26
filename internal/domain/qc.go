package domain

import (
	"fmt"
	"math"
)

type QCType string

const (
	QCStandard  QCType = "standard"
	QCBlank     QCType = "blank"
	QCDuplicate QCType = "duplicate"
)

type QCObservation struct {
	ID        string             `json:"id"`
	RunID     string             `json:"run_id"`
	Type      QCType             `json:"type"`
	Expected  map[string]float64 `json:"expected"`
	Observed  map[string]float64 `json:"observed"`
	Tolerance float64            `json:"tolerance"`
	Passed    bool               `json:"passed"`
	Details   map[string]float64 `json:"details"`
}

type QCReport struct {
	ID           string          `json:"id"`
	RunID        string          `json:"run_id"`
	Observations []QCObservation `json:"observations"`
	Passed       bool            `json:"passed"`
	Score        float64         `json:"score"`
	Reason       string          `json:"reason"`
}

func (observation *QCObservation) Evaluate() error {
	if observation.ID == "" || observation.RunID == "" {
		return fmt.Errorf("quality observation identity is required")
	}
	if observation.Tolerance <= 0 {
		return fmt.Errorf("quality tolerance must be positive")
	}
	if observation.Type != QCStandard && observation.Type != QCBlank && observation.Type != QCDuplicate {
		return fmt.Errorf("unsupported quality observation type")
	}
	observation.Details = map[string]float64{}
	observation.Passed = true
	for element, observed := range observation.Observed {
		expected := observation.Expected[element]
		deviation := math.Abs(observed - expected)
		observation.Details[element] = deviation
		if deviation > observation.Tolerance {
			observation.Passed = false
		}
	}
	return nil
}

func BuildQCReport(id, runID string, observations []QCObservation) (QCReport, error) {
	if len(observations) < 3 {
		return QCReport{}, fmt.Errorf("a run requires standard, blank, and duplicate observations")
	}
	report := QCReport{ID: id, RunID: runID, Observations: append([]QCObservation(nil), observations...), Passed: true, Score: 1}
	seen := map[QCType]bool{}
	for index := range report.Observations {
		if err := report.Observations[index].Evaluate(); err != nil {
			return QCReport{}, err
		}
		seen[report.Observations[index].Type] = true
		if !report.Observations[index].Passed {
			report.Passed = false
			report.Score -= 0.3
		}
	}
	if !seen[QCStandard] || !seen[QCBlank] || !seen[QCDuplicate] {
		return QCReport{}, fmt.Errorf("all three quality observation types are required")
	}
	if report.Passed {
		report.Reason = "all control observations are within limits"
	} else {
		report.Reason = "one or more control observations exceeded limits"
	}
	return report, nil
}
