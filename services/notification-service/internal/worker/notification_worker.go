package worker

import (
	"context"
	"fmt"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/services/notification-service/internal/provider"
	"github.com/cryptogate/realestate/services/notification-service/internal/repository"
)

type DeliveryProvider interface {
	provider.EmailProvider
	provider.SMSProvider
	provider.WhatsAppProvider
	provider.PushProvider
}

type Worker struct {
	dispatcher   *events.Dispatcher
	repo         *repository.PostgresNotificationRepository
	delivery     DeliveryProvider
	pollInterval time.Duration
	batchSize    int
	maxAttempts  int
}

func New(eventOutbox events.Outbox, repo *repository.PostgresNotificationRepository, delivery DeliveryProvider) *Worker {
	dispatcher := events.NewDispatcher(eventOutbox, 3, 2*time.Second)
	w := &Worker{
		dispatcher:   dispatcher,
		repo:         repo,
		delivery:     delivery,
		pollInterval: 2 * time.Second,
		batchSize:    50,
		maxAttempts:  3,
	}
	w.registerNotificationHandlers()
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
	now := time.Now().UTC()
	if err := w.dispatcher.DispatchPending(ctx, w.batchSize, now); err != nil {
		return err
	}
	return w.DeliverPending(ctx)
}

func (w *Worker) DeliverPending(ctx context.Context) error {
	records, err := w.repo.PendingNotifications(ctx, w.batchSize)
	if err != nil {
		return err
	}
	for _, record := range records {
		message := provider.Message{
			UserID:      record.UserID,
			Channel:     record.Channel,
			TemplateKey: record.TemplateKey,
			Payload:     record.Payload,
		}
		if _, err := w.send(ctx, message); err != nil {
			if markErr := w.repo.MarkNotificationFailed(ctx, record.ID, err.Error(), w.maxAttempts); markErr != nil {
				return markErr
			}
			continue
		}
		if err := w.repo.MarkNotificationSent(ctx, record.ID, time.Now().UTC()); err != nil {
			return err
		}
	}
	return nil
}

func (w *Worker) registerNotificationHandlers() {
	supported := []string{
		events.NotificationRequestedV1,
		events.LeadCreatedV1,
		events.PaymentSucceededV1,
		events.PaymentFailedV1,
		events.TourReadyForReviewV1,
		events.ListingPublishedV1,
		"listing.approved.v1",
		"listing.rejected.v1",
		"verification.approved.v1",
		"verification.rejected.v1",
	}
	for _, eventType := range supported {
		w.dispatcher.Register(eventType, w.repo.HandleEvent)
	}
}

func (w *Worker) send(ctx context.Context, message provider.Message) (*provider.DeliveryResult, error) {
	switch message.Channel {
	case "email":
		return w.delivery.SendEmail(ctx, message)
	case "sms":
		return w.delivery.SendSMS(ctx, message)
	case "whatsapp":
		return w.delivery.SendWhatsApp(ctx, message)
	case "push", "fcm":
		return w.delivery.SendPush(ctx, message)
	default:
		return nil, fmt.Errorf("unsupported notification channel %q", message.Channel)
	}
}
