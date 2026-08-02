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
type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }
func (s *Service) HandleEvent(c context.Context, e events.Envelope) error {
	return s.store.HandleEvent(c, e)
}
func (s *Service) PendingNotifications(c context.Context, limit int) ([]NotificationRecord, error) {
	return s.store.PendingNotifications(c, limit)
}
func (s *Service) MarkNotificationSent(c context.Context, id string, now time.Time) error {
	return s.store.MarkNotificationSent(c, id, now)
}
func (s *Service) MarkNotificationFailed(c context.Context, id, message string, max int) error {
	return s.store.MarkNotificationFailed(c, id, message, max)
}
