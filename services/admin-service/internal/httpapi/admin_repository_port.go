package httpapi

import (
	"context"

	"github.com/cryptogate/realestate/services/admin-service/internal/repository"
)

type AdminRepository interface {
	ListListings(ctx context.Context) ([]repository.Listing, error)
	GetListing(ctx context.Context, id string) (*repository.Listing, error)
	ReviewListing(ctx context.Context, input repository.ReviewInput) (*repository.Listing, error)
	ListVerification(ctx context.Context) (*repository.VerificationQueue, error)
	ReviewVerification(ctx context.Context, input repository.ReviewInput) (*repository.ReviewResult, error)
	ListTourJobs(ctx context.Context) ([]repository.TourJob, error)
	GetTourJob(ctx context.Context, id string) (*repository.TourJob, error)
	UpdateTourJobStatus(ctx context.Context, input repository.TourJobActionInput) (*repository.TourJob, error)
	ListPayments(ctx context.Context) ([]repository.PaymentOrder, error)
	RefundPayment(ctx context.Context, input repository.RefundInput) (*repository.Refund, error)
	CreditOwner(ctx context.Context, input repository.CreditInput) (*repository.SellerCredit, error)
	ListUsers(ctx context.Context) ([]repository.User, error)
	UpdateUserStatus(ctx context.Context, input repository.UserStatusInput) (*repository.User, error)
	ListAuditLogs(ctx context.Context) ([]repository.AuditLog, error)
}
