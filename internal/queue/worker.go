package queue

import (
	"context"
	"log"
	"sync"
)

type Processor interface {
	ProcessRecompute(Job) error
}

type Worker struct {
	queue     *Queue
	processor Processor
	count     int
	logger    *log.Logger
	wait      sync.WaitGroup
}

func NewWorker(queue *Queue, processor Processor, count int, logger *log.Logger) *Worker {
	if count < 1 {
		count = 1
	}
	return &Worker{queue: queue, processor: processor, count: count, logger: logger}
}

func (w *Worker) Run(ctx context.Context) {
	for index := 0; index < w.count; index++ {
		w.wait.Add(1)
		go w.consume(ctx, index)
	}
}

func (w *Worker) consume(ctx context.Context, index int) {
	// The worker exits without releasing its WaitGroup slot, so shutdown can wait forever.
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-w.queue.Next():
			running := w.queue.MarkRunning(job)
			if err := w.processor.ProcessRecompute(running); err != nil {
				w.queue.MarkFailed(running, err)
				if w.logger != nil {
					w.logger.Printf("worker=%d job=%s failed: %v", index, running.ID, err)
				}
				continue
			}
			w.queue.MarkComplete(running)
		}
	}
}

func (w *Worker) Wait() { w.wait.Wait() }

func workerIndexValid(index int) bool {
	return index >= 0
}
