package application

import (
	"fmt"
	"strings"

	"isotope-mixing-inversion-yq/internal/domain"
	"isotope-mixing-inversion-yq/internal/queue"
	"isotope-mixing-inversion-yq/internal/repository"
)

type ReviewService struct {
	store    *repository.Store
	jobs     *queue.Queue
	evidence *EvidenceService
}

type ReviewRequest struct {
	ResultID string `json:"result_id"`
	Publish  bool   `json:"publish"`
}

type RecomputeRequest struct {
	ScenarioID     string `json:"scenario_id"`
	SampleID       string `json:"sample_id"`
	IdempotencyKey string `json:"idempotency_key"`
}

func NewReviewService(store *repository.Store, jobs *queue.Queue, evidence ...*EvidenceService) *ReviewService {
	service := &ReviewService{store: store, jobs: jobs}
	if len(evidence) > 0 {
		service.evidence = evidence[0]
	} else {
		service.evidence = NewEvidenceService(store)
	}
	return service
}

func (s *ReviewService) Review(request ReviewRequest, actor string) (domain.InversionResult, domain.EvidenceBundle, error) {
	result, err := s.store.GetResult(request.ResultID)
	if err != nil {
		return domain.InversionResult{}, domain.EvidenceBundle{}, err
	}
	var bundle domain.EvidenceBundle
	if request.Publish {
		bundle, err = s.evidence.SealResult(result.ID, actor)
		if err != nil {
			return domain.InversionResult{}, domain.EvidenceBundle{}, err
		}
		result.EvidenceID = bundle.ID
	}
	if err := result.Review(request.Publish); err != nil {
		return domain.InversionResult{}, domain.EvidenceBundle{}, err
	}
	if err := s.store.SaveResult(result, result.Version-1); err != nil {
		return domain.InversionResult{}, domain.EvidenceBundle{}, err
	}
	action := "result_returned"
	if request.Publish {
		action = "result_published"
	}
	if err := s.store.AddAudit(domain.NewAudit(newID("audit"), "inversion_result", result.ID, action, actor, map[string]string{"evidence_id": result.EvidenceID, "status": string(result.Status)})); err != nil {
		return domain.InversionResult{}, domain.EvidenceBundle{}, err
	}
	return result, bundle, nil
}

func (s *ReviewService) EnqueueRecompute(request RecomputeRequest, actor string) (queue.Job, error) {
	if strings.TrimSpace(request.ScenarioID) == "" || strings.TrimSpace(request.SampleID) == "" {
		return queue.Job{}, fmt.Errorf("scenario_id and sample_id are required")
	}
	if _, err := s.store.GetScenario(request.ScenarioID); err != nil {
		return queue.Job{}, err
	}
	if _, err := s.store.GetSample(request.SampleID); err != nil {
		return queue.Job{}, err
	}
	key := strings.TrimSpace(request.IdempotencyKey)
	if key == "" {
		key = fmt.Sprintf("recompute:%s:%s", request.ScenarioID, request.SampleID)
	}
	job := queue.Job{ID: newID("job"), IdempotencyKey: key, ScenarioID: request.ScenarioID, SampleID: request.SampleID, LastError: "queued for recompute"}
	if err := s.jobs.Enqueue(job); err != nil {
		return queue.Job{}, err
	}
	if err := s.store.AddAudit(domain.NewAudit(newID("audit"), "recompute_job", job.ID, "recompute_queued", actor, map[string]string{"scenario_id": job.ScenarioID, "sample_id": job.SampleID, "idempotency_key": job.IdempotencyKey})); err != nil {
		return queue.Job{}, err
	}
	return job, nil
}

func (s *ReviewService) GetJob(id string) (queue.Job, bool) {
	return s.jobs.Get(id)
}

func (s *ReviewService) ListJobs() []queue.Job {
	return s.jobs.List()
}
