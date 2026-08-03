package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	repository "github.com/cryptogate/realestate/services/listing-service/internal/logic/listings"
)

type fakeListingRepository struct {
	createInput repository.CreatePropertyInput
	searchInput repository.SearchFilters
	updateInput repository.UpdatePropertyInput
	getOwner    string
	getID       string
	statusOwner string
	statusID    string
	statusValue string
}

func (f *fakeListingRepository) CreateProperty(ctx context.Context, input repository.CreatePropertyInput) (*repository.Property, error) {
	f.createInput = input
	return &repository.Property{ID: "property-1", OwnerUserID: input.OwnerUserID, Slug: "demo", Title: input.Title, Status: "draft"}, nil
}

func (f *fakeListingRepository) SearchPublished(ctx context.Context, filters repository.SearchFilters) ([]repository.PublicListing, error) {
	f.searchInput = filters
	return []repository.PublicListing{{ID: "property-1", Slug: "demo", Title: "Demo", District: filters.District}}, nil
}

func (f *fakeListingRepository) GetPublicBySlug(ctx context.Context, slug string) (*repository.PublicListing, error) {
	return &repository.PublicListing{ID: "property-1", Slug: slug, Title: "Demo"}, nil
}

func (f *fakeListingRepository) ListOwnerProperties(ctx context.Context, ownerUserID string) ([]repository.Property, error) {
	return []repository.Property{{ID: "property-1", OwnerUserID: ownerUserID}}, nil
}

func (f *fakeListingRepository) GetOwnerProperty(ctx context.Context, ownerUserID string, propertyID string) (*repository.Property, error) {
	f.getOwner = ownerUserID
	f.getID = propertyID
	return &repository.Property{ID: propertyID, OwnerUserID: ownerUserID}, nil
}

func (f *fakeListingRepository) UpdateOwnerProperty(ctx context.Context, ownerUserID string, propertyID string, input repository.UpdatePropertyInput) (*repository.Property, error) {
	f.getOwner = ownerUserID
	f.getID = propertyID
	f.updateInput = input
	title := ""
	if input.Title != nil {
		title = *input.Title
	}
	return &repository.Property{ID: propertyID, OwnerUserID: ownerUserID, Title: title}, nil
}

func (f *fakeListingRepository) DeleteDraftProperty(ctx context.Context, ownerUserID string, propertyID string) error {
	f.getOwner = ownerUserID
	f.getID = propertyID
	return nil
}

func (f *fakeListingRepository) UpdateOwnerStatus(ctx context.Context, ownerUserID string, propertyID string, status string) error {
	f.statusOwner = ownerUserID
	f.statusID = propertyID
	f.statusValue = status
	return nil
}

func TestPublicDetailDoesNotRequireAuth(t *testing.T) {
	repo := &fakeListingRepository{}
	mux := http.NewServeMux()
	ComposeListingAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/public/listings/demo", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
}

func TestOwnerUpdateUsesGoalPathAndOwnerHeader(t *testing.T) {
	repo := &fakeListingRepository{}
	mux := http.NewServeMux()
	ComposeListingAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPatch, "/v1/owner/listings/property-1", strings.NewReader(`{"title":"Updated"}`))
	req.Header.Set("X-User-ID", "owner-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.getOwner != "owner-1" || repo.getID != "property-1" || repo.updateInput.Title == nil || *repo.updateInput.Title != "Updated" {
		t.Fatalf("update call = owner %s id %s input %#v", repo.getOwner, repo.getID, repo.updateInput)
	}
}

func TestOwnerCreateListingRequiresUserHeaderAndCallsRepository(t *testing.T) {
	repo := &fakeListingRepository{}
	mux := http.NewServeMux()
	ComposeListingAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/listings", strings.NewReader(`{"title":"Demo","property_type":"house","sale_or_rent":"sale","feature_map":{"garden":"yes"}}`))
	req.Header.Set("X-User-ID", "owner-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.createInput.OwnerUserID != "owner-1" || repo.createInput.Features[0].Key != "garden" {
		t.Fatalf("create input = %#v", repo.createInput)
	}
}

func TestPublicSearchDoesNotRequireAuth(t *testing.T) {
	repo := &fakeListingRepository{}
	mux := http.NewServeMux()
	ComposeListingAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/public/search/listings?district=Colombo&bedrooms=3&land_size_min=8&max_land_size_perches=20&ai_tour_available=true", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.searchInput.District != "Colombo" || repo.searchInput.Bedrooms != 3 || repo.searchInput.LandSizeMin != 8 || repo.searchInput.LandSizeMax != 20 || repo.searchInput.AITourAvailable == nil || !*repo.searchInput.AITourAvailable {
		t.Fatalf("search input = %#v", repo.searchInput)
	}
}

func TestOwnerPublishUsesOwnerHeader(t *testing.T) {
	repo := &fakeListingRepository{}
	mux := http.NewServeMux()
	ComposeListingAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/listings/property-1/publish", nil)
	req.Header.Set("X-User-ID", "owner-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.statusOwner != "owner-1" || repo.statusID != "property-1" || repo.statusValue != "published" {
		t.Fatalf("status call = %s/%s/%s", repo.statusOwner, repo.statusID, repo.statusValue)
	}
}
