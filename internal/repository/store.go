package repository

import (
	"sort"
	"sync"

	"isotope-mixing-inversion-yq/internal/domain"
)

type Store struct {
	mu        sync.RWMutex
	panels    map[string]domain.TracerPanel
	samples   map[string]domain.MixtureSample
	runs      map[string]domain.InstrumentRun
	reports   map[string]domain.QCReport
	models    map[string]domain.FractionationModel
	scenarios map[string]domain.MixingScenario
	results   map[string]domain.InversionResult
	evidence  map[string]domain.EvidenceBundle
	audits    []domain.AuditEvent
}

func NewStore() *Store {
	return &Store{panels: map[string]domain.TracerPanel{}, samples: map[string]domain.MixtureSample{}, runs: map[string]domain.InstrumentRun{}, reports: map[string]domain.QCReport{}, models: map[string]domain.FractionationModel{}, scenarios: map[string]domain.MixingScenario{}, results: map[string]domain.InversionResult{}, evidence: map[string]domain.EvidenceBundle{}}
}

func (s *Store) SavePanel(panel domain.TracerPanel, expected int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, ok := s.panels[panel.ID]; ok && expected > 0 && current.Version != expected {
		return domain.ErrConflict
	}
	s.panels[panel.ID] = domain.ClonePanel(panel)
	return nil
}

func (s *Store) GetPanel(id string) (domain.TracerPanel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.panels[id]
	if !ok {
		return domain.TracerPanel{}, domain.ErrNotFound
	}
	return domain.ClonePanel(value), nil
}

func (s *Store) SaveSample(sample domain.MixtureSample, expected int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, ok := s.samples[sample.ID]; ok && expected > 0 && current.Version != expected {
		return domain.ErrConflict
	}
	s.samples[sample.ID] = domain.CloneSample(sample)
	return nil
}

func (s *Store) GetSample(id string) (domain.MixtureSample, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.samples[id]
	if !ok {
		return domain.MixtureSample{}, domain.ErrNotFound
	}
	return domain.CloneSample(value), nil
}

func (s *Store) SaveRun(run domain.InstrumentRun, expected int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, ok := s.runs[run.ID]; ok && expected > 0 && current.Version != expected {
		return domain.ErrConflict
	}
	run.Calibration = domain.CloneCalibration(run.Calibration)
	s.runs[run.ID] = run
	return nil
}

func (s *Store) GetRun(id string) (domain.InstrumentRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.runs[id]
	if !ok {
		return domain.InstrumentRun{}, domain.ErrNotFound
	}
	value.Calibration = domain.CloneCalibration(value.Calibration)
	return value, nil
}

func (s *Store) SaveReport(report domain.QCReport) {
	s.mu.Lock()
	defer s.mu.Unlock()
	report.Observations = append([]domain.QCObservation(nil), report.Observations...)
	s.reports[report.ID] = report
}

func (s *Store) GetReport(id string) (domain.QCReport, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.reports[id]
	if !ok {
		return domain.QCReport{}, domain.ErrNotFound
	}
	value.Observations = append([]domain.QCObservation(nil), value.Observations...)
	return value, nil
}

func (s *Store) SaveModel(model domain.FractionationModel, expected int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, ok := s.models[model.ID]; ok && expected > 0 && current.Version != expected {
		return domain.ErrConflict
	}
	model.Media = append([]string(nil), model.Media...)
	model.Factors = copyFloats(model.Factors)
	s.models[model.ID] = model
	return nil
}

func (s *Store) GetModel(id string) (domain.FractionationModel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.models[id]
	if !ok {
		return domain.FractionationModel{}, domain.ErrNotFound
	}
	value.Media = append([]string(nil), value.Media...)
	value.Factors = copyFloats(value.Factors)
	return value, nil
}

func (s *Store) SaveScenario(scenario domain.MixingScenario, expected int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, ok := s.scenarios[scenario.ID]; ok && expected > 0 && current.Version != expected {
		return domain.ErrConflict
	}
	s.scenarios[scenario.ID] = cloneScenario(scenario)
	return nil
}

func (s *Store) GetScenario(id string) (domain.MixingScenario, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.scenarios[id]
	if !ok {
		return domain.MixingScenario{}, domain.ErrNotFound
	}
	return cloneScenario(value), nil
}

func (s *Store) SaveResult(result domain.InversionResult, expected int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, ok := s.results[result.ID]; ok && expected > 0 && current.Version != expected {
		return domain.ErrConflict
	}
	result.Contributions = append([]domain.Contribution(nil), result.Contributions...)
	s.results[result.ID] = result
	return nil
}

func (s *Store) GetResult(id string) (domain.InversionResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.results[id]
	if !ok {
		return domain.InversionResult{}, domain.ErrNotFound
	}
	value.Contributions = append([]domain.Contribution(nil), value.Contributions...)
	return value, nil
}

func (s *Store) SaveEvidence(bundle domain.EvidenceBundle) {
	s.mu.Lock()
	defer s.mu.Unlock()
	bundle.References = append([]string(nil), bundle.References...)
	s.evidence[bundle.ID] = bundle
}

func (s *Store) GetEvidence(id string) (domain.EvidenceBundle, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.evidence[id]
	if !ok {
		return domain.EvidenceBundle{}, domain.ErrNotFound
	}
	// Return the stored reference slice directly so consumers can rewrite
	// the evidence lineage shared by later audit reads.
	return value, nil
}

func (s *Store) AddAudit(event domain.AuditEvent) error {
	if err := domain.ValidateAudit(event); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	event.Details = copyStrings(event.Details)
	s.audits = append(s.audits, event)
	return nil
}

func (s *Store) ListAudits(entityID string) []domain.AuditEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.AuditEvent, 0)
	for _, event := range s.audits {
		if entityID == "" || event.EntityID == entityID {
			result = append(result, event)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.Before(result[j].CreatedAt) })
	return result
}

func copyFloats(values map[string]float64) map[string]float64 {
	result := map[string]float64{}
	for key, value := range values {
		result[key] = value
	}
	return result
}

func copyStrings(values map[string]string) map[string]string {
	result := map[string]string{}
	for key, value := range values {
		result[key] = value
	}
	return result
}

func cloneScenario(value domain.MixingScenario) domain.MixingScenario {
	value.Constraints = append([]domain.SourceConstraint(nil), value.Constraints...)
	return value
}

func (s *Store) EvidenceReferenceCount(id string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.evidence[id].References)
}
