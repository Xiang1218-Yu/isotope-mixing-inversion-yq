package application

import (
	"fmt"
	"strings"

	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/repository"
)

type ScenarioService struct {
	store *repository.Store
}

type CreateModelRequest struct {
	ID             string             `json:"id"`
	PanelID        string             `json:"panel_id"`
	Name           string             `json:"name"`
	Media          []string           `json:"media"`
	MinTemperature float64            `json:"min_temperature"`
	MaxTemperature float64            `json:"max_temperature"`
	Factors        map[string]float64 `json:"factors"`
}

type CreateScenarioRequest struct {
	ID          string                    `json:"id"`
	Name        string                    `json:"name"`
	SampleID    string                    `json:"sample_id"`
	PanelID     string                    `json:"panel_id"`
	ModelID     string                    `json:"model_id"`
	Constraints []domain.SourceConstraint `json:"constraints"`
	Threshold   float64                   `json:"threshold"`
}

func NewScenarioService(store *repository.Store) *ScenarioService {
	return &ScenarioService{store: store}
}

func (s *ScenarioService) CreateModel(request CreateModelRequest, actor string) (domain.FractionationModel, error) {
	panelID := strings.TrimSpace(request.PanelID)
	if panelID == "" {
		return domain.FractionationModel{}, fmt.Errorf("panel_id is required to validate model tracers")
	}
	return s.CreateModelForPanel(panelID, request, actor)
}

func (s *ScenarioService) CreateModelForPanel(panelID string, request CreateModelRequest, actor string) (domain.FractionationModel, error) {
	panel, err := s.store.GetPanel(panelID)
	if err != nil {
		return domain.FractionationModel{}, err
	}
	model := domain.FractionationModel{ID: request.ID, Name: strings.TrimSpace(request.Name), Media: normalizeElements(request.Media), MinTemperature: request.MinTemperature, MaxTemperature: request.MaxTemperature, Factors: request.Factors, Version: 1}
	if model.ID == "" {
		model.ID = newID("model")
	}
	if err := domain.ValidateFractionation(model, panel.Elements); err != nil {
		return domain.FractionationModel{}, err
	}
	if _, err := s.store.GetModel(model.ID); err == nil {
		return domain.FractionationModel{}, domain.JoinRule(domain.ErrConflict, "fractionation model already exists")
	}
	if err := s.store.SaveModel(model, 0); err != nil {
		return domain.FractionationModel{}, err
	}
	if err := s.record(model.ID, "model_created", actor, map[string]string{"panel_id": panel.ID, "media": strings.Join(model.Media, ",")}); err != nil {
		return domain.FractionationModel{}, err
	}
	return model, nil
}

func (s *ScenarioService) Create(request CreateScenarioRequest, actor string) (domain.MixingScenario, error) {
	sample, err := s.store.GetSample(request.SampleID)
	if err != nil {
		return domain.MixingScenario{}, err
	}
	panel, err := s.store.GetPanel(request.PanelID)
	if err != nil {
		return domain.MixingScenario{}, err
	}
	if sample.PanelID != panel.ID {
		return domain.MixingScenario{}, fmt.Errorf("sample and panel references do not match")
	}
	model, err := s.store.GetModel(request.ModelID)
	if err != nil {
		return domain.MixingScenario{}, err
	}
	if !model.Supports(sample.Medium, sample.Temperature, panel.Elements) {
		return domain.MixingScenario{}, domain.JoinRule(domain.ErrQualityGate, "fractionation model is incompatible with the sample")
	}
	threshold := request.Threshold
	if threshold <= 0 {
		threshold = 0.5
	}
	scenario := domain.MixingScenario{ID: request.ID, Name: strings.TrimSpace(request.Name), SampleID: sample.ID, PanelID: panel.ID, ModelID: model.ID, Constraints: append([]domain.SourceConstraint(nil), request.Constraints...), Threshold: threshold, Status: domain.ScenarioDraft, Version: 1}
	scenario.Constraints = domain.CloneConstraints(scenario.Constraints)
	if scenario.ID == "" {
		scenario.ID = newID("scenario")
	}
	if err := domain.ValidateScenario(scenario, len(panel.Sources)); err != nil {
		return domain.MixingScenario{}, err
	}
	if err := scenario.Prepare(); err != nil {
		return domain.MixingScenario{}, err
	}
	if _, err := s.store.GetScenario(scenario.ID); err == nil {
		return domain.MixingScenario{}, domain.JoinRule(domain.ErrConflict, "mixing scenario already exists")
	}
	if err := s.store.SaveScenario(scenario, 0); err != nil {
		return domain.MixingScenario{}, err
	}
	if err := s.record(scenario.ID, "scenario_prepared", actor, map[string]string{"sample_id": sample.ID, "model_id": model.ID, "constraint_span": fmt.Sprintf("%.4f", domain.ConstraintSpan(scenario.Constraints))}); err != nil {
		return domain.MixingScenario{}, err
	}
	return scenario, nil
}

func (s *ScenarioService) GetModel(id string) (domain.FractionationModel, error) {
	if strings.TrimSpace(id) == "" {
		return domain.FractionationModel{}, fmt.Errorf("model id is required")
	}
	return s.store.GetModel(id)
}

func (s *ScenarioService) GetScenario(id string) (domain.MixingScenario, error) {
	if strings.TrimSpace(id) == "" {
		return domain.MixingScenario{}, fmt.Errorf("scenario id is required")
	}
	return s.store.GetScenario(id)
}

func (s *ScenarioService) record(entityID, action, actor string, details map[string]string) error {
	if strings.TrimSpace(actor) == "" {
		actor = "system"
	}
	return s.store.AddAudit(domain.NewAudit(newID("audit"), "mixing_scenario", entityID, action, actor, details))
}
