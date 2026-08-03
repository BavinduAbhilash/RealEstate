package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	repository "github.com/cryptogate/realestate/services/analytics-service/internal/logic/analytics"
)

type fakeAnalyticsRepository struct {
	input       repository.EventInput
	ownerID     string
	propertyID  string
	adminCalled bool
}

func (f *fakeAnalyticsRepository) RecordEvent(ctx context.Context, input repository.EventInput) (*repository.Event, error) {
	f.input = input
	return &repository.Event{ID: "event-1", PropertyID: input.PropertyID, AnonymousID: input.AnonymousID, EventType: input.EventType}, nil
}

func (f *fakeAnalyticsRepository) OwnerListingAnalytics(ctx context.Context, ownerUserID string, propertyID string) (*repository.OwnerListingAnalytics, error) {
	f.ownerID = ownerUserID
	f.propertyID = propertyID
	return &repository.OwnerListingAnalytics{PropertyID: propertyID, Views: 4, TourOpens: 2}, nil
}

func (f *fakeAnalyticsRepository) AdminAnalyticsOverview(ctx context.Context) (*repository.AdminAnalyticsOverview, error) {
	f.adminCalled = true
	return &repository.AdminAnalyticsOverview{TotalEvents: 6, ListingViews: 4}, nil
}

func TestRecordPublicAnalyticsEventDoesNotRequireAuth(t *testing.T) {
	repo := &fakeAnalyticsRepository{}
	mux := http.NewServeMux()
	ComposeAnalyticsAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/public/analytics/events", strings.NewReader(`{"property_id":"p1","anonymous_id":"visitor-1","event_type":"listing_view","event_payload":{"source":"test"}}`))
	req.Header.Set("User-Agent", "test-agent")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.input.PropertyID != "p1" || repo.input.AnonymousID != "visitor-1" || repo.input.UserAgent != "test-agent" {
		t.Fatalf("input = %#v", repo.input)
	}
}

func TestOwnerListingAnalyticsUsesOwnerHeader(t *testing.T) {
	repo := &fakeAnalyticsRepository{}
	mux := http.NewServeMux()
	ComposeAnalyticsAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/owner/listings/property-1/analytics", nil)
	req.Header.Set("X-User-ID", "owner-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.ownerID != "owner-1" || repo.propertyID != "property-1" {
		t.Fatalf("analytics call = %s/%s", repo.ownerID, repo.propertyID)
	}
}

func TestAdminAnalyticsOverviewRequiresAdminRole(t *testing.T) {
	repo := &fakeAnalyticsRepository{}
	mux := http.NewServeMux()
	ComposeAnalyticsAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/admin/analytics/overview", nil)
	req.Header.Set("X-User-ID", "admin-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("status without role = %d", rr.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/admin/analytics/overview", nil)
	req.Header.Set("X-User-ID", "admin-1")
	req.Header.Set("X-Role", "ADMIN")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if !repo.adminCalled {
		t.Fatal("admin overview was not loaded")
	}
}
