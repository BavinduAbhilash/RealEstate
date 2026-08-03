package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	repository "github.com/cryptogate/realestate/services/user-service/internal/logic/users"
)

type fakeUserRepository struct {
	upsertInput repository.AuthIdentity
	ownerInput  repository.OwnerProfileInput
	statusUser  string
	statusValue string
}

func (f *fakeUserRepository) UpsertUser(ctx context.Context, input repository.AuthIdentity) (*repository.User, error) {
	f.upsertInput = input
	return &repository.User{ID: "user-1", ProviderUID: input.ProviderUID, Email: input.Email, Roles: input.Roles, Status: "active"}, nil
}

func (f *fakeUserRepository) GetUser(ctx context.Context, userID string) (*repository.User, error) {
	return &repository.User{ID: userID, Status: "active"}, nil
}

func (f *fakeUserRepository) AssignRole(ctx context.Context, userID string, roleCode string) error {
	return nil
}

func (f *fakeUserRepository) UpsertOwnerProfile(ctx context.Context, input repository.OwnerProfileInput) (*repository.OwnerProfile, error) {
	f.ownerInput = input
	return &repository.OwnerProfile{ID: "owner-profile-1", UserID: input.UserID, FullName: input.FullName}, nil
}

func (f *fakeUserRepository) GetOwnerProfile(ctx context.Context, userID string) (*repository.OwnerProfile, error) {
	return &repository.OwnerProfile{ID: "owner-profile-1", UserID: userID}, nil
}

func (f *fakeUserRepository) UpsertBuyerProfile(ctx context.Context, input repository.BuyerProfileInput) (*repository.BuyerProfile, error) {
	return &repository.BuyerProfile{ID: "buyer-profile-1", UserID: input.UserID, PreferredLocations: input.PreferredLocations}, nil
}

func (f *fakeUserRepository) GetBuyerProfile(ctx context.Context, userID string) (*repository.BuyerProfile, error) {
	return &repository.BuyerProfile{ID: "buyer-profile-1", UserID: userID}, nil
}

func (f *fakeUserRepository) UpdateUserStatus(ctx context.Context, userID string, status string) (*repository.User, error) {
	f.statusUser = userID
	f.statusValue = status
	return &repository.User{ID: userID, Status: status}, nil
}

func TestMeUpsertsMockIdentityFromHeaders(t *testing.T) {
	repo := &fakeUserRepository{}
	mux := http.NewServeMux()
	ComposeUserAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	req.Header.Set("X-Provider-UID", "dev-owner")
	req.Header.Set("X-Email", "owner@example.test")
	req.Header.Set("X-Role", "OWNER")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.upsertInput.ProviderUID != "dev-owner" || repo.upsertInput.Email != "owner@example.test" || len(repo.upsertInput.Roles) != 1 {
		t.Fatalf("upsert input = %#v", repo.upsertInput)
	}
}

func TestOwnerProfileRequiresUserHeader(t *testing.T) {
	repo := &fakeUserRepository{}
	mux := http.NewServeMux()
	ComposeUserAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/owner/profile", strings.NewReader(`{"full_name":"Nimal"}`))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rr.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/owner/profile", strings.NewReader(`{"full_name":"Nimal"}`))
	req.Header.Set("X-User-ID", "user-1")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.ownerInput.UserID != "user-1" || repo.ownerInput.FullName != "Nimal" {
		t.Fatalf("owner input = %#v", repo.ownerInput)
	}

	req = httptest.NewRequest(http.MethodPatch, "/v1/owner/profile", strings.NewReader(`{"full_name":"Updated"}`))
	req.Header.Set("X-User-ID", "user-1")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("patch status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.ownerInput.FullName != "Updated" {
		t.Fatalf("patch owner input = %#v", repo.ownerInput)
	}
}

func TestAdminSuspendRequiresAdminRole(t *testing.T) {
	repo := &fakeUserRepository{}
	mux := http.NewServeMux()
	ComposeUserAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/admin/users/user-1/suspend", nil)
	req.Header.Set("X-Role", "OWNER")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rr.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/admin/users/user-1/suspend", nil)
	req.Header.Set("X-Role", "ADMIN")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.statusUser != "user-1" || repo.statusValue != "suspended" {
		t.Fatalf("status update = %s/%s", repo.statusUser, repo.statusValue)
	}
}
