package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	repository "github.com/cryptogate/realestate/services/tour-service/internal/logic/tours"
)

type fakeTourJobRepository struct {
	input    repository.CreateTourJobInput
	getOwner string
	getID    string
	tourID   string
}

func (f *fakeTourJobRepository) CreateTourJob(ctx context.Context, input repository.CreateTourJobInput) (*repository.TourJob, error) {
	f.input = input
	return &repository.TourJob{ID: "job-1", PropertyID: input.PropertyID, VideoMediaAssetID: input.VideoMediaAssetID, CreatedBy: input.OwnerUserID, Status: "pending"}, nil
}

func (f *fakeTourJobRepository) GetOwnerTourJob(ctx context.Context, ownerUserID string, tourJobID string) (*repository.TourJob, error) {
	f.getOwner = ownerUserID
	f.getID = tourJobID
	return &repository.TourJob{ID: tourJobID, CreatedBy: ownerUserID, Status: "pending"}, nil
}

func (f *fakeTourJobRepository) CancelOwnerTourJob(ctx context.Context, ownerUserID string, tourJobID string) (*repository.TourJob, error) {
	f.getOwner = ownerUserID
	f.getID = tourJobID
	return &repository.TourJob{ID: tourJobID, CreatedBy: ownerUserID, Status: "cancelled"}, nil
}

func (f *fakeTourJobRepository) GetPublishedTourBySlug(ctx context.Context, slug string) (*repository.PublicTour, error) {
	return &repository.PublicTour{
		ID:         "tour-1",
		PropertyID: "property-1",
		Slug:       slug,
		Status:     "published",
		Manifest:   repository.TourManifest{TourID: "tour-1", PropertyID: "property-1", Version: 1},
	}, nil
}

func (f *fakeTourJobRepository) PublishOwnerTour(ctx context.Context, ownerUserID string, tourID string) (*repository.PublicTour, error) {
	f.getOwner = ownerUserID
	f.tourID = tourID
	return &repository.PublicTour{
		ID:         tourID,
		PropertyID: "property-1",
		Slug:       "demo-tour",
		Status:     "published",
		Manifest:   repository.TourManifest{TourID: tourID, PropertyID: "property-1", Version: 1},
	}, nil
}

func TestCreateTourJobRequiresOwnerHeaderAndVideo(t *testing.T) {
	repo := &fakeTourJobRepository{}
	mux := http.NewServeMux()
	ComposeTourAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/listings/property-1/tour-jobs", strings.NewReader(`{"video_media_asset_id":"video-1"}`))
	req.Header.Set("X-User-ID", "owner-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.input.PropertyID != "property-1" || repo.input.OwnerUserID != "owner-1" || repo.input.VideoMediaAssetID != "video-1" {
		t.Fatalf("input = %#v", repo.input)
	}
}

func TestOwnerGetAndCancelTourJobUseOwnerHeader(t *testing.T) {
	repo := &fakeTourJobRepository{}
	mux := http.NewServeMux()
	ComposeTourAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/owner/tour-jobs/job-1", nil)
	req.Header.Set("X-User-ID", "owner-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.getOwner != "owner-1" || repo.getID != "job-1" {
		t.Fatalf("get call = %s/%s", repo.getOwner, repo.getID)
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/owner/tour-jobs/job-1/cancel", nil)
	req.Header.Set("X-User-ID", "owner-1")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
}

func TestPublicTourManifestDoesNotRequireAuth(t *testing.T) {
	repo := &fakeTourJobRepository{}
	mux := http.NewServeMux()
	ComposeTourAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/public/tours/demo-tour/manifest", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
}

func TestOwnerPublishTourUsesOwnerHeader(t *testing.T) {
	repo := &fakeTourJobRepository{}
	mux := http.NewServeMux()
	ComposeTourAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/owner/tours/tour-1/publish", nil)
	req.Header.Set("X-User-ID", "owner-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.getOwner != "owner-1" || repo.tourID != "tour-1" {
		t.Fatalf("publish call = %s/%s", repo.getOwner, repo.tourID)
	}
}
