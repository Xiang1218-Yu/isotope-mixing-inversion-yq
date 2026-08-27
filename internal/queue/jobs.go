package queue

import (
	"fmt"
	"sync"
	"time"

	"isotope-mixing-inversion-yq/internal/domain"
)

type JobStatus string

const (
	JobQueued   JobStatus = "queued"
	JobRunning  JobStatus = "running"
	JobComplete JobStatus = "complete"
	JobFailed   JobStatus = "failed"
)

type Job struct {
	ID             string    `json:"id"`
	IdempotencyKey string    `json:"idempotency_key"`
	ScenarioID     string    `json:"scenario_id"`
	SampleID       string    `json:"sample_id"`
	Attempt        int       `json:"attempt"`
	Status         JobStatus `json:"status"`
	LastError      string    `json:"last_error"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Queue struct {
	mu    sync.RWMutex
	jobs  chan Job
	byKey map[string]Job
	byID  map[string]Job
}

func NewQueue(size int) *Queue {
	if size < 1 {
		size = 1
	}
	return &Queue{jobs: make(chan Job, size), byKey: map[string]Job{}, byID: map[string]Job{}}
}

func (q *Queue) Enqueue(job Job) error {
	if job.ID == "" || job.IdempotencyKey == "" || job.ScenarioID == "" || job.SampleID == "" {
		return fmt.Errorf("job identity and references are required")
	}
	q.mu.Lock()
	if previous, ok := q.byKey[job.IdempotencyKey]; ok {
		q.mu.Unlock()
		if previous.Status == JobFailed {
			return domain.JoinRule(domain.ErrDuplicate, "idempotency key already failed and needs a new key")
		}
		return domain.JoinRule(domain.ErrDuplicate, "idempotency key already has an active task")
	}
	now := time.Now().UTC()
	job.Status = JobQueued
	job.Attempt = 0
	job.CreatedAt = now
	job.UpdatedAt = now
	q.byKey[job.IdempotencyKey] = job
	q.byID[job.ID] = job
	q.mu.Unlock()
	select {
	case q.jobs <- job:
		return nil
	default:
		q.mu.Lock()
		delete(q.byKey, job.IdempotencyKey)
		delete(q.byID, job.ID)
		q.mu.Unlock()
		return fmt.Errorf("recompute queue is full")
	}
}

func (q *Queue) Next() <-chan Job { return q.jobs }

func (q *Queue) Remove(id string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	job, ok := q.byID[id]
	if !ok || job.Status != JobQueued {
		return false
	}
	delete(q.byID, id)
	delete(q.byKey, job.IdempotencyKey)
	return true
}

func (q *Queue) MarkRunning(job Job) Job {
	q.mu.Lock()
	defer q.mu.Unlock()
	job.Attempt++
	job.Status = JobRunning
	job.UpdatedAt = time.Now().UTC()
	q.byID[job.ID] = job
	q.byKey[job.IdempotencyKey] = job
	return job
}

func (q *Queue) MarkComplete(job Job) Job {
	q.mu.Lock()
	defer q.mu.Unlock()
	job.Status = JobComplete
	job.UpdatedAt = time.Now().UTC()
	q.byID[job.ID] = job
	q.byKey[job.IdempotencyKey] = job
	return job
}

func (q *Queue) MarkFailed(job Job, err error) Job {
	q.mu.Lock()
	defer q.mu.Unlock()
	job.Status = JobFailed
	job.LastError = err.Error()
	job.UpdatedAt = time.Now().UTC()
	q.byID[job.ID] = job
	q.byKey[job.IdempotencyKey] = job
	return job
}

func (q *Queue) Get(id string) (Job, bool) {
	q.mu.RLock()
	defer q.mu.RUnlock()
	job, ok := q.byID[id]
	return job, ok
}

func (q *Queue) List() []Job {
	q.mu.RLock()
	defer q.mu.RUnlock()
	result := make([]Job, 0, len(q.byID))
	for _, job := range q.byID {
		result = append(result, job)
	}
	return result
}
