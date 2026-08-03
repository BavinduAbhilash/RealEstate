package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	repository "github.com/cryptogate/realestate/services/verification-service/internal/logic/verification"
)

type fakeVerificationRepository struct {
	identityInput repository.IdentityVerificationInput
	documentInput repository.PropertyDocumentInput
	adminUserID   string
	adminEntityID string
	adminApproved bool
	adminReason   string
}

func (f *fakeVerificationRepository) SubmitIdentity(ctx context.Context, input repository.IdentityVerificationInput) (*repository.OwnerVerification, error) {
	f.identityInput = input
	return &repository.OwnerVerification{ID: "verification-1", UserID: input.UserID, VerificationType: input.VerificationType, Status: "pending"}, nil
}

func (f *fakeVerificationRepository) OwnerStatus(ctx context.Context, userID string) ([]repository.OwnerVerification, error) {
	return []repository.OwnerVerification{{ID: "verification-1", UserID: userID, Status: "pending"}}, nil
}

func (f *fakeVerificationRepository) SubmitPropertyDocument(ctx context.Context, input repository.PropertyDocumentInput) (*repository.PropertyDocument, error) {
	f.documentInput = input
	return &repository.PropertyDocument{ID: "document-1", PropertyID: input.PropertyID, OwnerUserID: input.OwnerUserID, DocumentType: input.DocumentType, MediaAssetID: input.MediaAssetID, Status: "pending"}, nil
}

func (f *fakeVerificationRepository) OwnerPropertyDocuments(ctx context.Context, ownerUserID string, propertyID string) ([]repository.PropertyDocument, error) {
	return []repository.PropertyDocument{{ID: "document-1", PropertyID: propertyID, OwnerUserID: ownerUserID}}, nil
}

func (f *fakeVerificationRepository) PublicTrustScore(ctx context.Context, propertyID string) (*repository.TrustScore, error) {
	return &repository.TrustScore{PropertyID: propertyID, DocumentsUploaded: true, Score: 15, UpdatedAt: time.Now().UTC()}, nil
}

func (f *fakeVerificationRepository) ReviewQueue(ctx context.Context) (*repository.ReviewQueue, error) {
	return &repository.ReviewQueue{OwnerVerifications: []repository.OwnerVerification{{ID: "verification-1", Status: "pending"}}}, nil
}

func (f *fakeVerificationRepository) AdminReview(ctx context.Context, adminUserID string, entityID string, approved bool, reason string) error {
	f.adminUserID = adminUserID
	f.adminEntityID = entityID
	f.adminApproved = approved
	f.adminReason = reason
	return nil
}

func TestOwnerVerificationRoutesRequireUserAndUseGoalPaths(t *testing.T) {
	repo := &fakeVerificationRepository{}
	mux := http.NewServeMux()
	ComposeVerificationAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/owner/verification/identity", strings.NewReader(`{"verification_type":"nic"}`))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rr.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/owner/verification/identity", strings.NewReader(`{"verification_type":"nic"}`))
	req.Header.Set("X-User-ID", "owner-1")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.identityInput.UserID != "owner-1" || repo.identityInput.VerificationType != "nic" {
		t.Fatalf("identity input = %#v", repo.identityInput)
	}
}

func TestOwnerPropertyDocumentRouteCapturesOwnershipInput(t *testing.T) {
	repo := &fakeVerificationRepository{}
	mux := http.NewServeMux()
	ComposeVerificationAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/owner/listings/property-1/documents", strings.NewReader(`{"document_type":"deed","media_asset_id":"media-1"}`))
	req.Header.Set("X-User-ID", "owner-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.documentInput.OwnerUserID != "owner-1" || repo.documentInput.PropertyID != "property-1" || repo.documentInput.DocumentType != "deed" {
		t.Fatalf("document input = %#v", repo.documentInput)
	}
}

func TestPublicTrustScoreDoesNotRequireAuth(t *testing.T) {
	repo := &fakeVerificationRepository{}
	mux := http.NewServeMux()
	ComposeVerificationAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/public/listings/property-1/trust-score", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
}

func TestAdminReviewRoutesRequireAdminRole(t *testing.T) {
	repo := &fakeVerificationRepository{}
	mux := http.NewServeMux()
	ComposeVerificationAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/admin/verification", nil)
	req.Header.Set("X-Role", "OWNER")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rr.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/admin/verification/verification-1/reject", strings.NewReader(`{"reason":"missing document"}`))
	req.Header.Set("X-User-ID", "admin-1")
	req.Header.Set("X-Role", "ADMIN")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.adminUserID != "admin-1" || repo.adminEntityID != "verification-1" || repo.adminApproved || repo.adminReason != "missing document" {
		t.Fatalf("admin review input = %#v", repo)
	}
}
