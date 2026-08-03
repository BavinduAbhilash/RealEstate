package notifications

import (
	"context"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"time"
)

type Store interface {
	HandleEvent(context.Context, events.Envelope) error
	PendingNotifications(context.Context, int) ([]NotificationRecord, error)
	MarkNotificationSent(context.Context, string, time.Time) error
	MarkNotificationFailed(context.Context, string, string, int) error
}
type NotificationUseCases struct{ store Store }

func NewNotificationUseCases(store Store) *NotificationUseCases {
	return &NotificationUseCases{store: store}
}
func (s *NotificationUseCases) HandleEvent(c context.Context, e events.Envelope) error {
	return s.store.HandleEvent(c, e)
}
func (s *NotificationUseCases) PendingNotifications(c context.Context, limit int) ([]NotificationRecord, error) {
	return s.store.PendingNotifications(c, limit)
}
func (s *NotificationUseCases) MarkNotificationSent(c context.Context, id string, now time.Time) error {
	return s.store.MarkNotificationSent(c, id, now)
}
func (s *NotificationUseCases) MarkNotificationFailed(c context.Context, id, message string, max int) error {
	return s.store.MarkNotificationFailed(c, id, message, max)
}
