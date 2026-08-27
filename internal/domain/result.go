package domain

import (
	"fmt"
	"math"
)

type ResultStatus string

const (
	ResultDraft       ResultStatus = "draft"
	ResultNeedsReview ResultStatus = "needs_review"
	ResultApproved    ResultStatus = "approved"
	ResultPublished   ResultStatus = "published"
	ResultReturned    ResultStatus = "returned"
)

type Contribution struct {
	SourceID   string  `json:"source_id"`
	Proportion float64 `json:"proportion"`
	Lower      float64 `json:"lower"`
	Upper      float64 `json:"upper"`
}

type Diagnostics struct {
	Residual         float64 `json:"residual"`
	Rank             int     `json:"rank"`
	Condition        float64 `json:"condition"`
	Identifiable     bool    `json:"identifiable"`
	CrossesThreshold bool    `json:"crosses_threshold"`
	Iterations       int     `json:"iterations"`
}

type InversionResult struct {
	ID            string         `json:"id"`
	ScenarioID    string         `json:"scenario_id"`
	SampleID      string         `json:"sample_id"`
	ModelID       string         `json:"model_id"`
	InputVersion  int            `json:"input_version"`
	Contributions []Contribution `json:"contributions"`
	Diagnostics   Diagnostics    `json:"diagnostics"`
	Status        ResultStatus   `json:"status"`
	EvidenceID    string         `json:"evidence_id"`
	Version       int            `json:"version"`
	CreatedAt     string         `json:"created_at"`
}

func ValidateContributions(items []Contribution, tolerance float64) error {
	if len(items) < 2 {
		return fmt.Errorf("at least two contributions are required")
	}
	total := 0.0
	for _, item := range items {
		if item.SourceID == "" || item.Proportion < -tolerance || item.Proportion > 1+tolerance || item.Lower < -tolerance || item.Upper > 1+tolerance || item.Lower > item.Upper {
			return fmt.Errorf("contribution bounds are invalid")
		}
		total += item.Proportion
	}
	if math.Abs(total-1) > tolerance*10 {
		return fmt.Errorf("contribution total %.6f is outside tolerance", total)
	}
	return nil
}

func (result *InversionResult) MarkForReview() {
	if result.Diagnostics.CrossesThreshold || !result.Diagnostics.Identifiable {
		result.Status = ResultNeedsReview
	} else {
		result.Status = ResultApproved
	}
	result.Version++
}

func (result *InversionResult) Review(publish bool) error {
	if result.Status != ResultNeedsReview && result.Status != ResultApproved {
		return fmt.Errorf("result is not reviewable from %s", result.Status)
	}
	if publish {
		result.Status = ResultPublished
	} else {
		result.Status = ResultReturned
	}
	result.Version++
	return nil
}

func ResultThresholdCrossed(items []Contribution, threshold float64) bool {
	for _, item := range items {
		if item.Lower <= threshold && item.Upper >= threshold {
			return true
		}
	}
	return false
}
