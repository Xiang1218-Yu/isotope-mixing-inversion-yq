package application

import (
	"fmt"
	"strings"
	"time"

	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/repository"
)

type EvidenceService struct {
	store *repository.Store
}

func NewEvidenceService(store *repository.Store) *EvidenceService {
	return &EvidenceService{store: store}
}

func (s *EvidenceService) SealResult(resultID, actor string) (domain.EvidenceBundle, error) {
	result, err := s.store.GetResult(resultID)
	if err != nil {
		return domain.EvidenceBundle{}, err
	}
	snapshot, err := s.store.BuildSnapshot(result.SampleID, result.ScenarioID)
	if err != nil {
		return domain.EvidenceBundle{}, err
	}
	bundle := domain.EvidenceBundle{ID: newID("evidence"), ResultID: result.ID, PanelVersion: snapshot.Panel.Version, SampleVersion: snapshot.Sample.Version, ScenarioVersion: snapshot.Scenario.Version, CalibrationID: snapshot.Run.Calibration.ID, Digest: snapshot.Digest, SealedAt: time.Now().UTC(), References: repository.SnapshotReferences(snapshot)}
	if !bundle.IsSealed() {
		return domain.EvidenceBundle{}, fmt.Errorf("evidence bundle failed sealing validation")
	}
	bundle.References = append([]string(nil), bundle.References...)
	s.store.SaveEvidence(bundle)
	if err := s.store.AddAudit(domain.NewAudit(newID("audit"), "evidence_bundle", bundle.ID, "evidence_sealed", actor, map[string]string{"result_id": result.ID, "digest": bundle.Digest})); err != nil {
		return domain.EvidenceBundle{}, err
	}
	return bundle, nil
}

func (s *EvidenceService) Get(id string) (domain.EvidenceBundle, error) {
	if strings.TrimSpace(id) == "" {
		return domain.EvidenceBundle{}, fmt.Errorf("evidence id is required")
	}
	return s.store.GetEvidence(id)
}

func hasEvidenceLineage(bundle domain.EvidenceBundle) bool {
	return len(bundle.References) >= 4
}
