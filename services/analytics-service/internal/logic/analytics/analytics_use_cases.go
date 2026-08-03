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

type AnalyticsUseCases struct{ store Store }

func NewAnalyticsUseCases(store Store) *AnalyticsUseCases { return &AnalyticsUseCases{store: store} }

func (s *AnalyticsUseCases) RecordEvent(ctx context.Context, input EventInput) (*Event, error) {
	return s.store.RecordEvent(ctx, input)
}

func (s *AnalyticsUseCases) OwnerListingAnalytics(ctx context.Context, ownerID, propertyID string) (*OwnerListingAnalytics, error) {
	return s.store.OwnerListingAnalytics(ctx, ownerID, propertyID)
}

func (s *AnalyticsUseCases) AdminAnalyticsOverview(ctx context.Context) (*AdminAnalyticsOverview, error) {
	return s.store.AdminAnalyticsOverview(ctx)
}
