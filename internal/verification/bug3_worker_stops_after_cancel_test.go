package verification

import (
	"context"
	"log"
	"testing"
	"time"

	"isotope-mixing-inversion-yq/internal/queue"
)

type blockingProcessor struct { started chan struct{}; release chan struct{} }
func (p *blockingProcessor) ProcessRecompute(queue.Job) error { close(p.started); <-p.release; return nil }

func TestBug3WorkerStopsAfterCancel(t *testing.T) {
	q := queue.NewQueue(1)
	if err := q.Enqueue(queue.Job{ID:"job-1", IdempotencyKey:"key-1", ScenarioID:"scenario-1", SampleID:"sample-1"}); err != nil { t.Fatal(err) }
	processor := &blockingProcessor{started:make(chan struct{}), release:make(chan struct{})}
	worker := queue.NewWorker(q, processor, 1, log.Default())
	ctx, cancel := context.WithCancel(context.Background()); worker.Run(ctx)
	select { case <-processor.started: case <-time.After(time.Second): t.Fatal("worker did not start") }
	cancel(); done := make(chan struct{}); go func(){ worker.Wait(); close(done) }()
	select { case <-done: case <-time.After(100*time.Millisecond): close(processor.release); worker.Wait(); t.Fatal("worker wait did not return after cancellation") }
	close(processor.release)
}

func TestBug3IdleWorkerStopsAfterCancel(t *testing.T) {
	q := queue.NewQueue(1); processor := &blockingProcessor{started:make(chan struct{}), release:make(chan struct{})}
	worker := queue.NewWorker(q, processor, 1, log.Default()); ctx, cancel := context.WithCancel(context.Background()); worker.Run(ctx); cancel()
	done := make(chan struct{}); go func(){ worker.Wait(); close(done) }()
	select { case <-done: case <-time.After(time.Second): t.Fatal("idle worker did not stop") }
}
