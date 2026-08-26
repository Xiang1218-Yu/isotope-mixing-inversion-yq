package application

import (
	"errors"
	"fmt"
	"strings"

	"isotope-mixing-inversion-yq/internal/config"
	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/queue"
	"isotope-mixing-inversion-yq/internal/repository"
	"isotope-mixing-inversion-yq/internal/solver"
)

type InversionService struct {
	store *repository.Store
	cfg   config.Config
}

type SubmitInversionRequest struct {
	ScenarioID string `json:"scenario_id"`
	SampleID   string `json:"sample_id"`
}

func NewInversionService(store *repository.Store, cfg config.Config) *InversionService {
	return &InversionService{store: store, cfg: cfg}
}

func (s *InversionService) Submit(request SubmitInversionRequest, actor string) (domain.InversionResult, error) {
	snapshot, err := s.store.BuildSnapshot(request.SampleID, request.ScenarioID)
	if err != nil {
		return domain.InversionResult{}, err
	}
	snapshot.Run.Calibration = domain.CloneCalibration(snapshot.Run.Calibration)
	if err := s.validateGate(snapshot); err != nil {
		return domain.InversionResult{}, err
	}
	scenario := snapshot.Scenario
	if err := scenario.Start(); err != nil {
		return domain.InversionResult{}, err
	}
	if err := s.store.SaveScenario(scenario, snapshot.Scenario.Version); err != nil {
		return domain.InversionResult{}, err
	}
	result, err := s.solve(snapshot, newID("result"))
	if err != nil {
		scenario.Finish(false)
		_ = s.store.SaveScenario(scenario, snapshot.Scenario.Version+1)
		return domain.InversionResult{}, err
	}
	scenario.Finish(true)
	if err := s.store.SaveScenario(scenario, scenario.Version-1); err != nil {
		return domain.InversionResult{}, err
	}
	if err := s.store.SaveResult(result, 0); err != nil {
		return domain.InversionResult{}, err
	}
	resultCount := len(s.store.ScenarioResults(scenario.ID))
	if err := s.record(result.ID, "inversion_completed", actor, map[string]string{"scenario_id": scenario.ID, "status": string(result.Status), "residual": fmt.Sprintf("%.6f", result.Diagnostics.Residual), "source_count": fmt.Sprint(len(result.Contributions)), "scenario_result_count": fmt.Sprint(resultCount), "uncertainty_error": fmt.Sprintf("%.6f", solver.WeightedError(snapshot.Sample.Uncertainty, snapshot.Panel.Elements)), "first_interval_width": firstIntervalWidth(result)}); err != nil {
		return domain.InversionResult{}, err
	}
	return result, nil
}

func firstIntervalWidth(result domain.InversionResult) string {
	if len(result.Contributions) == 0 {
		return "0"
	}
	return fmt.Sprintf("%.6f", solver.IntervalWidth([2]float64{result.Contributions[0].Lower, result.Contributions[0].Upper}))
}

func (s *InversionService) ProcessRecompute(job queue.Job) error {
	snapshot, err := s.store.BuildSnapshot(job.SampleID, job.ScenarioID)
	if err != nil {
		return err
	}
	if err := s.validateGate(snapshot); err != nil {
		return err
	}
	result, err := s.solve(snapshot, newID("recompute"))
	if err != nil {
		return err
	}
	if err := s.store.SaveResult(result, 0); err != nil {
		return err
	}
	return s.record(result.ID, "recompute_completed", "recompute-worker", map[string]string{"job_id": job.ID, "idempotency_key": job.IdempotencyKey, "input_digest": snapshot.Digest})
}

func (s *InversionService) GetResult(id string) (domain.InversionResult, error) {
	return s.store.GetResult(id)
}

func (s *InversionService) ListResults(filter repository.QueryFilter) []domain.InversionResult {
	return s.store.ListResults(filter)
}

func (s *InversionService) validateGate(snapshot repository.InputSnapshot) error {
	if snapshot.Sample.Status != domain.SampleEligible {
		return domain.JoinRule(domain.ErrQualityGate, "sample has not passed the quality gate")
	}
	if snapshot.Run.Status != domain.RunPassed || !snapshot.Report.Passed {
		return domain.JoinRule(domain.ErrQualityGate, "instrument run quality control has not passed")
	}
	if snapshot.Scenario.SampleID != snapshot.Sample.ID || snapshot.Scenario.PanelID != snapshot.Panel.ID {
		return errors.New("scenario references do not match the input snapshot")
	}
	if !snapshot.Model.Supports(snapshot.Sample.Medium, snapshot.Sample.Temperature, snapshot.Panel.Elements) {
		return domain.JoinRule(domain.ErrQualityGate, "fractionation model is no longer compatible with the sample")
	}
	return nil
}

func (s *InversionService) solve(snapshot repository.InputSnapshot, resultID string) (domain.InversionResult, error) {
	return solver.Solve(solver.Input{Panel: snapshot.Panel, Sample: snapshot.Sample, Model: snapshot.Model, Scenario: snapshot.Scenario, Tolerance: s.cfg.SolverTolerance, Iterations: s.cfg.SolverBudget(), Uncertainty: s.cfg.UncertaintyBudget()}, resultID, nowString())
}

func (s *InversionService) record(entityID, action, actor string, details map[string]string) error {
	if strings.TrimSpace(actor) == "" {
		actor = "system"
	}
	return s.store.AddAudit(domain.NewAudit(newID("audit"), "inversion_result", entityID, action, actor, details))
}

func snapshotCalibrationVersion(snapshot repository.InputSnapshot) string {
	return snapshot.Run.Calibration.Version
}
