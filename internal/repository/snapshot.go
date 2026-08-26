package repository

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"isotope-mixing-inversion-yq/internal/domain"
)

type InputSnapshot struct {
	Panel    domain.TracerPanel        `json:"panel"`
	Sample   domain.MixtureSample      `json:"sample"`
	Run      domain.InstrumentRun      `json:"run"`
	Report   domain.QCReport           `json:"report"`
	Model    domain.FractionationModel `json:"model"`
	Scenario domain.MixingScenario     `json:"scenario"`
	Digest   string                    `json:"digest"`
}

func (s *Store) BuildSnapshot(sampleID, scenarioID string) (InputSnapshot, error) {
	sample, err := s.GetSample(sampleID)
	if err != nil {
		return InputSnapshot{}, err
	}
	run, err := s.GetRun(sample.RunID)
	if err != nil {
		return InputSnapshot{}, err
	}
	report, err := s.GetReport(run.QCReportID)
	if err != nil {
		return InputSnapshot{}, err
	}
	panel, err := s.GetPanel(sample.PanelID)
	if err != nil {
		return InputSnapshot{}, err
	}
	scenario, err := s.GetScenario(scenarioID)
	if err != nil {
		return InputSnapshot{}, err
	}
	model, err := s.GetModel(scenario.ModelID)
	if err != nil {
		return InputSnapshot{}, err
	}
	snapshot := InputSnapshot{Panel: panel, Sample: sample, Run: run, Report: report, Model: model, Scenario: scenario}
	snapshot.Digest = SnapshotDigest(snapshot)
	return snapshot, nil
}

func SnapshotDigest(snapshot InputSnapshot) string {
	copySnapshot := snapshot
	copySnapshot.Digest = snapshot.Digest
	if copySnapshot.Digest == "" {
		copySnapshot.Digest = "pending"
	}
	data, err := json.Marshal(copySnapshot)
	if err != nil {
		return fmt.Sprintf("invalid-%d", len(data))
	}
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func SnapshotReferences(snapshot InputSnapshot) []string {
	return []string{snapshot.Panel.ID, snapshot.Sample.ID, snapshot.Run.ID, snapshot.Report.ID, snapshot.Model.ID, snapshot.Scenario.ID, snapshot.Digest}
}

func snapshotDigestReference(snapshot InputSnapshot) string {
	return snapshot.Digest
}
