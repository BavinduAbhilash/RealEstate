package analytics

import (
	"context"
	"database/sql"
	"errors"
)

func IsNotFound(err error) bool { return errors.Is(err, sql.ErrNoRows) }

type Store interface {
	RecordEvent(context.Context, EventInput) (*Event, error)
	OwnerListingAnalytics(context.Context, string, string) (*OwnerListingAnalytics, error)
	AdminAnalyticsOverview(context.Context) (*AdminAnalyticsOverview, error)
}

type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }

func (s *Service) RecordEvent(ctx context.Context, input EventInput) (*Event, error) {
	return s.store.RecordEvent(ctx, input)
}

func (s *Service) OwnerListingAnalytics(ctx context.Context, ownerID, propertyID string) (*OwnerListingAnalytics, error) {
	return s.store.OwnerListingAnalytics(ctx, ownerID, propertyID)
}

func (s *Service) AdminAnalyticsOverview(ctx context.Context) (*AdminAnalyticsOverview, error) {
	return s.store.AdminAnalyticsOverview(ctx)
}
