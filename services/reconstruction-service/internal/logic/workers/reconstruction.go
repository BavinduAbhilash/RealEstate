package workers

import (
	"context"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
)

type ReconstructionStarter interface {
	StartForPaymentEvent(ctx context.Context, envelope events.Envelope) error
}

type Worker struct {
	dispatcher   *events.Dispatcher
	pollInterval time.Duration
	batchSize    int
}

func New(eventOutbox events.Outbox, starter ReconstructionStarter) *Worker {
	dispatcher := events.NewDispatcher(eventOutbox, 3, 2*time.Second)
	dispatcher.Register(events.PaymentSucceededV1, starter.StartForPaymentEvent)
	return &Worker{dispatcher: dispatcher, pollInterval: 2 * time.Second, batchSize: 25}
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
