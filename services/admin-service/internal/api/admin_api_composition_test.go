package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	repository "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin"
)

type fakeAdminRepository struct {
	reviewListingInput repository.ReviewInput
	refundInput        repository.RefundInput
	tourActionInput    repository.TourJobActionInput
}

func (f *fakeAdminRepository) ListListings(ctx context.Context) ([]repository.Listing, error) {
	return []repository.Listing{{ID: "listing-1", Status: "pending_review"}}, nil
}

func (f *fakeAdminRepository) GetListing(ctx context.Context, id string) (*repository.Listing, error) {
	return &repository.Listing{ID: id, Status: "pending_review"}, nil
}

func (f *fakeAdminRepository) ReviewListing(ctx context.Context, input repository.ReviewInput) (*repository.Listing, error) {
	f.reviewListingInput = input
	status := "approved"
	if !input.Approved {
		status = "rejected"
	}
	return &repository.Listing{ID: input.EntityID, Status: status, UpdatedAt: time.Now().UTC()}, nil
}

func (f *fakeAdminRepository) ListVerification(ctx context.Context) (*repository.VerificationQueue, error) {
	return &repository.VerificationQueue{}, nil
}

func (f *fakeAdminRepository) ReviewVerification(ctx context.Context, input repository.ReviewInput) (*repository.ReviewResult, error) {
	return &repository.ReviewResult{EntityType: "owner_verification", EntityID: input.EntityID, Status: "approved"}, nil
}

func (f *fakeAdminRepository) ListTourJobs(ctx context.Context) ([]repository.TourJob, error) {
	return []repository.TourJob{{ID: "job-1", Status: "quality_failed"}}, nil
}

func (f *fakeAdminRepository) GetTourJob(ctx context.Context, id string) (*repository.TourJob, error) {
	return &repository.TourJob{ID: id, Status: "quality_failed"}, nil
}

func (f *fakeAdminRepository) UpdateTourJobStatus(ctx context.Context, input repository.TourJobActionInput) (*repository.TourJob, error) {
	f.tourActionInput = input
	return &repository.TourJob{ID: input.JobID, Status: "quality_checking"}, nil
}

func (f *fakeAdminRepository) ListPayments(ctx context.Context) ([]repository.PaymentOrder, error) {
	return []repository.PaymentOrder{{ID: "order-1", Status: "payment_success"}}, nil
}

func (f *fakeAdminRepository) RefundPayment(ctx context.Context, input repository.RefundInput) (*repository.Refund, error) {
	f.refundInput = input
	return &repository.Refund{ID: "refund-1", PaymentOrderID: input.PaymentOrderID, Amount: input.Amount, Status: "refunded"}, nil
}

func (f *fakeAdminRepository) CreditOwner(ctx context.Context, input repository.CreditInput) (*repository.SellerCredit, error) {
	return &repository.SellerCredit{ID: "credit-1", UserID: "owner-1", Amount: input.Amount, Status: "active"}, nil
}

func (f *fakeAdminRepository) ListUsers(ctx context.Context) ([]repository.User, error) {
	return []repository.User{{ID: "user-1", Status: "active"}}, nil
}

func (f *fakeAdminRepository) UpdateUserStatus(ctx context.Context, input repository.UserStatusInput) (*repository.User, error) {
	return &repository.User{ID: input.UserID, Status: input.Status}, nil
}

func (f *fakeAdminRepository) ListAuditLogs(ctx context.Context) ([]repository.AuditLog, error) {
	return []repository.AuditLog{{ID: "audit-1", Action: "listing.approve"}}, nil
}

func TestAdminRoutesRequireAdminRoleAndUser(t *testing.T) {
	repo := &fakeAdminRepository{}
	mux := http.NewServeMux()
	ComposeAdminAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/admin/listings", nil)
	req.Header.Set("X-Role", "OWNER")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rr.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/admin/listings", nil)
	req.Header.Set("X-Role", "ADMIN")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 without X-User-ID", rr.Code)
	}
}

func TestApproveListingPassesAdminActorAndEntity(t *testing.T) {
	repo := &fakeAdminRepository{}
	mux := http.NewServeMux()
	ComposeAdminAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/admin/listings/listing-1/approve", nil)
	req.Header.Set("X-Role", "ADMIN")
	req.Header.Set("X-User-ID", "admin-1")
	req.Header.Set("X-Forwarded-For", "203.0.113.1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.reviewListingInput.Actor.AdminUserID != "admin-1" || repo.reviewListingInput.Actor.IPAddress != "203.0.113.1" || repo.reviewListingInput.EntityID != "listing-1" || !repo.reviewListingInput.Approved {
		t.Fatalf("review input = %#v", repo.reviewListingInput)
	}
}

func TestRefundPaymentUsesRequestAmountAndReason(t *testing.T) {
	repo := &fakeAdminRepository{}
	mux := http.NewServeMux()
	ComposeAdminAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/admin/payments/order-1/refund", strings.NewReader(`{"amount":5000,"reason":"duplicate charge"}`))
	req.Header.Set("X-Role", "SUPER_ADMIN")
	req.Header.Set("X-User-ID", "admin-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.refundInput.PaymentOrderID != "order-1" || repo.refundInput.Amount != 5000 || repo.refundInput.Reason != "duplicate charge" {
		t.Fatalf("refund input = %#v", repo.refundInput)
	}
}

func TestRetryTourJobUsesAdminAction(t *testing.T) {
	repo := &fakeAdminRepository{}
	mux := http.NewServeMux()
	ComposeAdminAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/admin/tour-jobs/job-1/retry", nil)
	req.Header.Set("X-Role", "ADMIN")
	req.Header.Set("X-User-ID", "admin-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.tourActionInput.JobID != "job-1" || repo.tourActionInput.Action != "retry" {
		t.Fatalf("tour action input = %#v", repo.tourActionInput)
	}
}
