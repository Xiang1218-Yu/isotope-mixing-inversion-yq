package application

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/repository"
)

type CatalogService struct {
	store *repository.Store
}

type CreatePanelRequest struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Elements []string `json:"elements"`
}

type AddSourceRequest struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Medium      string             `json:"medium"`
	Values      map[string]float64 `json:"values"`
	Uncertainty map[string]float64 `json:"uncertainty"`
}

func NewCatalogService(store *repository.Store) *CatalogService {
	return &CatalogService{store: store}
}

func (s *CatalogService) CreatePanel(request CreatePanelRequest, actor string) (domain.TracerPanel, error) {
	panel := domain.TracerPanel{
		ID:        request.ID,
		Name:      strings.TrimSpace(request.Name),
		Elements:  normalizeElements(request.Elements),
		Version:   1,
		CreatedAt: nowString(),
	}
	if panel.ID == "" {
		panel.ID = newID("panel")
	}
	if err := domain.ValidatePanel(panel); err != nil {
		return domain.TracerPanel{}, err
	}
	if _, err := s.store.GetPanel(panel.ID); err == nil {
		return domain.TracerPanel{}, domain.JoinRule(domain.ErrConflict, "panel already exists")
	}
	if err := s.store.SavePanel(panel, 0); err != nil {
		return domain.TracerPanel{}, err
	}
	if err := s.record(panel.ID, "panel_created", actor, map[string]string{"elements": fmt.Sprint(len(panel.Elements))}); err != nil {
		return domain.TracerPanel{}, err
	}
	return panel, nil
}

func (s *CatalogService) AddSource(panelID string, request AddSourceRequest, actor string) (domain.TracerPanel, error) {
	panel, err := s.store.GetPanel(panelID)
	if err != nil {
		return domain.TracerPanel{}, err
	}
	source := domain.SourceSignature{ID: request.ID, Name: strings.TrimSpace(request.Name), Medium: strings.TrimSpace(request.Medium), Values: request.Values, Uncertainty: request.Uncertainty}
	if source.ID == "" {
		source.ID = newID("source")
	}
	if err := panel.AddSource(source); err != nil {
		return domain.TracerPanel{}, err
	}
	if err := s.store.SavePanel(panel, panel.Version-1); err != nil {
		return domain.TracerPanel{}, err
	}
	if err := s.record(panel.ID, "source_added", actor, map[string]string{"source_id": source.ID, "source_medium": source.Medium}); err != nil {
		return domain.TracerPanel{}, err
	}
	return panel, nil
}

func (s *CatalogService) GetPanel(id string) (domain.TracerPanel, error) {
	if strings.TrimSpace(id) == "" {
		return domain.TracerPanel{}, fmt.Errorf("panel id is required")
	}
	return s.store.GetPanel(id)
}

func (s *CatalogService) ListPanels(search string) []domain.TracerPanel {
	return s.store.ListPanels(strings.TrimSpace(search))
}

func (s *CatalogService) record(entityID, action, actor string, details map[string]string) error {
	if strings.TrimSpace(actor) == "" {
		actor = "system"
	}
	event := domain.NewAudit(newID("audit"), "tracer_panel", entityID, action, actor, details)
	return s.store.AddAudit(event)
}

func normalizeElements(elements []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(elements))
	for _, element := range elements {
		value := strings.TrimSpace(element)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func nowString() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func newID(prefix string) string {
	buffer := make([]byte, 9)
	if _, err := rand.Read(buffer); err != nil {
		return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
	}
	return prefix + "-" + hex.EncodeToString(buffer)
}
