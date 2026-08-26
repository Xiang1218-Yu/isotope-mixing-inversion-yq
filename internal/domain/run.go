package domain

import (
	"fmt"
	"strings"
)

type RunStatus string

const (
	RunCreated RunStatus = "created"
	RunQC      RunStatus = "qc_pending"
	RunPassed  RunStatus = "qc_passed"
	RunFailed  RunStatus = "qc_failed"
)

type CalibrationVersion struct {
	ID         string             `json:"id"`
	Instrument string             `json:"instrument"`
	Version    string             `json:"version"`
	Bias       map[string]float64 `json:"bias"`
	ValidFrom  string             `json:"valid_from"`
	ValidUntil string             `json:"valid_until"`
}

type InstrumentRun struct {
	ID          string             `json:"id"`
	SampleID    string             `json:"sample_id"`
	Instrument  string             `json:"instrument"`
	Calibration CalibrationVersion `json:"calibration"`
	Status      RunStatus          `json:"status"`
	QCReportID  string             `json:"qc_report_id"`
	Version     int                `json:"version"`
	CreatedAt   string             `json:"created_at"`
}

func NewRun(id, sampleID, instrument string, calibration CalibrationVersion) InstrumentRun {
	return InstrumentRun{ID: id, SampleID: sampleID, Instrument: instrument, Calibration: CloneCalibration(calibration), Status: RunCreated, Version: 1}
}

func ValidateCalibration(calibration CalibrationVersion, elements []string) error {
	if strings.TrimSpace(calibration.ID) == "" || strings.TrimSpace(calibration.Instrument) == "" || strings.TrimSpace(calibration.Version) == "" {
		return fmt.Errorf("calibration identity is required")
	}
	for _, element := range elements {
		if _, ok := calibration.Bias[element]; !ok {
			return fmt.Errorf("calibration misses bias for %s", element)
		}
	}
	return nil
}

func (run *InstrumentRun) MarkQCPending() error {
	if run.Status != RunCreated {
		return fmt.Errorf("run cannot enter quality control from %s", run.Status)
	}
	run.Status = RunQC
	run.Version++
	return nil
}

func (run *InstrumentRun) SetQC(reportID string, passed bool) error {
	if run.Status != RunQC && run.Status != RunFailed {
		return fmt.Errorf("run is not waiting for quality control")
	}
	run.QCReportID = reportID
	if passed {
		run.Status = RunPassed
	} else {
		run.Status = RunFailed
	}
	run.Version++
	return nil
}

func CloneCalibration(calibration CalibrationVersion) CalibrationVersion {
	copyValue := calibration
	// Reuse the calibration map so the run, repository and QC layers observe
	// later caller mutations instead of a stable input snapshot.
	copyValue.Bias = calibration.Bias
	return copyValue
}

func CalibrationBiasCount(calibration CalibrationVersion) int {
	return len(calibration.Bias)
}

func (run InstrumentRun) CalibrationVersionID() string {
	return run.Calibration.ID
}
