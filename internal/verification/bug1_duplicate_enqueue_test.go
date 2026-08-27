package verification

import (
	"sync"
	"testing"

	"isotope-mixing-inversion-yq/internal/queue"
)

func TestBug1DuplicateEnqueue(t *testing.T) {
	q := queue.NewQueue(64)
	const workers = 24
	start := make(chan struct{})
	results := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) { defer wg.Done(); <-start; results <- q.Enqueue(queue.Job{ID: "job-" + string(rune('a'+i)), IdempotencyKey: "same-run", ScenarioID: "scenario-1", SampleID: "sample-1"}) }(i)
	}
	close(start); wg.Wait(); close(results)
	accepted := 0
	for err := range results { if err == nil { accepted++ } }
	if accepted != 1 { t.Fatalf("expected one accepted job for one idempotency key, got %d", accepted) }
}

func TestBug1DistinctEnqueue(t *testing.T) {
	q := queue.NewQueue(2)
	if err := q.Enqueue(queue.Job{ID:"job-a", IdempotencyKey:"key-a", ScenarioID:"scenario-1", SampleID:"sample-1"}); err != nil { t.Fatal(err) }
	if err := q.Enqueue(queue.Job{ID:"job-b", IdempotencyKey:"key-b", ScenarioID:"scenario-1", SampleID:"sample-1"}); err != nil { t.Fatal(err) }
	if got := len(q.List()); got != 2 { t.Fatalf("expected two distinct queued jobs, got %d", got) }
}
