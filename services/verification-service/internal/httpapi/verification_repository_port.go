package httpapi

import (
	"context"

	"github.com/cryptogate/realestate/services/verification-service/internal/repository"
)

type VerificationRepository interface {
	SubmitIdentity(ctx context.Context, input repository.IdentityVerificationInput) (*repository.OwnerVerification, error)
	OwnerStatus(ctx context.Context, userID string) ([]repository.OwnerVerification, error)
	SubmitPropertyDocument(ctx context.Context, input repository.PropertyDocumentInput) (*repository.PropertyDocument, error)
	OwnerPropertyDocuments(ctx context.Context, ownerUserID string, propertyID string) ([]repository.PropertyDocument, error)
	PublicTrustScore(ctx context.Context, propertyID string) (*repository.TrustScore, error)
	ReviewQueue(ctx context.Context) (*repository.ReviewQueue, error)
	AdminReview(ctx context.Context, adminUserID string, entityID string, approved bool, reason string) error
}
