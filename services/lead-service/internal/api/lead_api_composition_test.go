package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	repository "github.com/cryptogate/realestate/services/lead-service/internal/logic/leads"
)

type fakeLeadRepository struct {
	createInput repository.AnonymousLeadInput
	listOwner   string
	getOwner    string
	getID       string
	statusOwner string
	statusID    string
	statusValue string
}

func (f *fakeLeadRepository) CreateAnonymousLead(ctx context.Context, input repository.AnonymousLeadInput) (*repository.Lead, error) {
	f.createInput = input
	return &repository.Lead{ID: "lead-1", PropertyID: input.PropertyID, Name: input.Name, Phone: input.Phone, Status: "new"}, nil
}

func (f *fakeLeadRepository) ListOwnerLeads(ctx context.Context, ownerUserID string) ([]repository.Lead, error) {
	f.listOwner = ownerUserID
	return []repository.Lead{{ID: "lead-1", OwnerUserID: ownerUserID}}, nil
}

func (f *fakeLeadRepository) GetOwnerLead(ctx context.Context, ownerUserID string, leadID string) (*repository.Lead, error) {
	f.getOwner = ownerUserID
	f.getID = leadID
	return &repository.Lead{ID: leadID, OwnerUserID: ownerUserID}, nil
}

func (f *fakeLeadRepository) UpdateOwnerLeadStatus(ctx context.Context, ownerUserID string, leadID string, status string) error {
	f.statusOwner = ownerUserID
	f.statusID = leadID
	f.statusValue = status
	return nil
}

func TestCreateAnonymousLeadDoesNotRequireAuth(t *testing.T) {
	repo := &fakeLeadRepository{}
	mux := http.NewServeMux()
	ComposeLeadAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/public/listings/property-1/leads", strings.NewReader(`{"name":"Nimal","phone":"+9477","message":"Hello","visitor_id":"v1"}`))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.createInput.PropertyID != "property-1" || repo.createInput.VisitorID != "v1" {
		t.Fatalf("create input = %#v", repo.createInput)
	}
}

func TestOwnerLeadRoutesRequireOwnerHeader(t *testing.T) {
	repo := &fakeLeadRepository{}
	mux := http.NewServeMux()
	ComposeLeadAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/owner/leads", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rr.Code)
	}

	req = httptest.NewRequest(http.MethodPatch, "/v1/owner/leads/lead-1/status", strings.NewReader(`{"status":"contacted"}`))
	req.Header.Set("X-User-ID", "owner-1")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.statusOwner != "owner-1" || repo.statusID != "lead-1" || repo.statusValue != "contacted" {
		t.Fatalf("status input = %s/%s/%s", repo.statusOwner, repo.statusID, repo.statusValue)
	}
}
