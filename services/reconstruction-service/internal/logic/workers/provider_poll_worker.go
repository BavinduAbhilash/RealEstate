package workers

import (
	"context"
	"time"
)

type PendingReconstructionProcessor interface {
	ProcessPending(ctx context.Context, limit int) error
}

type ProviderPollWorker struct {
	processor PendingReconstructionProcessor
	interval  time.Duration
	batchSize int
}

func NewProviderPollWorker(processor PendingReconstructionProcessor, interval time.Duration, batchSize int) *ProviderPollWorker {
	if interval <= 0 {
		interval = 20 * time.Second
	}
	if batchSize <= 0 {
		batchSize = 10
	}
	return &ProviderPollWorker{processor: processor, interval: interval, batchSize: batchSize}
}

func (w *ProviderPollWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		_ = w.ProcessOnce(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *ProviderPollWorker) ProcessOnce(ctx context.Context) error {
	return w.processor.ProcessPending(ctx, w.batchSize)
}
