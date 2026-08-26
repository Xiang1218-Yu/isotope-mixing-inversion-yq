package verification

import (
	"context"
	"isotope-mixing-inversion-yq/internal/queue"
	"testing"
	"time"
)

type bug010Processor struct{}

func (bug010Processor) ProcessRecompute(queue.Job) error { return nil }

func TestBug010WorkerWaitReturnsAfterCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	w := queue.NewWorker(queue.NewQueue(1), bug010Processor{}, 1, nil)
	w.Run(ctx)
	cancel()
	done := make(chan struct{})
	go func() { w.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(300 * time.Millisecond):
		t.Fatal("worker Wait blocked after cancellation")
	}
}

func TestBug010QueueReportsNoPendingJobs(t *testing.T) {
	if got := len(queue.NewQueue(1).List()); got != 0 {
		t.Fatalf("pending jobs=%d", got)
	}
}
