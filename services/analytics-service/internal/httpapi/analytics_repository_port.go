package httpapi

import (
	"context"

	"github.com/cryptogate/realestate/services/analytics-service/internal/repository"
)

type AnalyticsRepository interface {
	RecordEvent(ctx context.Context, input repository.EventInput) (*repository.Event, error)
	OwnerListingAnalytics(ctx context.Context, ownerUserID string, propertyID string) (*repository.OwnerListingAnalytics, error)
	AdminAnalyticsOverview(ctx context.Context) (*repository.AdminAnalyticsOverview, error)
}
