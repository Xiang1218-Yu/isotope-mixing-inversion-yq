package application

import (
	"fmt"
	"strings"

	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/repository"
)

type SampleService struct {
	store *repository.Store
}

type CreateSampleRequest struct {
	ID          string             `json:"id"`
	PanelID     string             `json:"panel_id"`
	Name        string             `json:"name"`
	Medium      string             `json:"medium"`
	Temperature float64            `json:"temperature"`
	Observed    map[string]float64 `json:"observed"`
	Uncertainty map[string]float64 `json:"uncertainty"`
}

func NewSampleService(store *repository.Store) *SampleService {
	return &SampleService{store: store}
}

func (s *SampleService) Create(request CreateSampleRequest, actor string) (domain.MixtureSample, error) {
	panel, err := s.store.GetPanel(request.PanelID)
	if err != nil {
		return domain.MixtureSample{}, err
	}
	sample := domain.NewSample(request.ID, panel.ID, strings.TrimSpace(request.Name), strings.TrimSpace(request.Medium), request.Temperature, request.Observed, request.Uncertainty)
	if sample.ID == "" {
		sample.ID = newID("sample")
	}
	sample.CreatedAt = nowString()
	if err := domain.ValidateSample(sample, panel.Elements); err != nil {
		return domain.MixtureSample{}, err
	}
	if _, err := s.store.GetSample(sample.ID); err == nil {
		return domain.MixtureSample{}, domain.JoinRule(domain.ErrConflict, "sample already exists")
	}
	if err := s.store.SaveSample(sample, 0); err != nil {
		return domain.MixtureSample{}, err
	}
	if err := s.record(sample.ID, "sample_created", actor, map[string]string{"panel_id": panel.ID, "medium": sample.Medium}); err != nil {
		return domain.MixtureSample{}, err
	}
	return sample, nil
}

func (s *SampleService) Get(id string) (domain.MixtureSample, error) {
	if strings.TrimSpace(id) == "" {
		return domain.MixtureSample{}, fmt.Errorf("sample id is required")
	}
	return s.store.GetSample(id)
}

func (s *SampleService) List(filter repository.QueryFilter) []domain.MixtureSample {
	return s.store.ListSamples(filter)
}

func (s *SampleService) record(entityID, action, actor string, details map[string]string) error {
	if strings.TrimSpace(actor) == "" {
		actor = "system"
	}
	return s.store.AddAudit(domain.NewAudit(newID("audit"), "mixture_sample", entityID, action, actor, details))
}
