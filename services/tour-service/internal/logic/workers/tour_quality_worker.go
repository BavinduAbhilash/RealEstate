package workers

import (
	"context"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/services/tour-service/internal/quality"
)

type QualityRunner interface {
	RunQualityCheck(ctx context.Context, tourJobID string, checker quality.VideoChecker) error
}

type Worker struct {
	dispatcher   *events.Dispatcher
	runner       QualityRunner
	checker      quality.VideoChecker
	pollInterval time.Duration
	batchSize    int
}

func New(eventOutbox events.Outbox, runner QualityRunner, checker quality.VideoChecker) *Worker {
	dispatcher := events.NewDispatcher(eventOutbox, 3, 2*time.Second)
	w := &Worker{dispatcher: dispatcher, runner: runner, checker: checker, pollInterval: 2 * time.Second, batchSize: 25}
	dispatcher.Register(events.VideoQualityCheckRequestedV1, w.handleEvent)
	return w
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.pollInterval)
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

func (w *Worker) ProcessOnce(ctx context.Context) error {
	return w.dispatcher.DispatchPending(ctx, w.batchSize, time.Now().UTC())
}

func (w *Worker) handleEvent(ctx context.Context, envelope events.Envelope) error {
	tourJobID, _ := envelope.Payload["tour_job_id"].(string)
	if tourJobID == "" {
		return nil
	}
	return w.runner.RunQualityCheck(ctx, tourJobID, w.checker)
}
