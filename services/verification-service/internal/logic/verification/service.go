package verification

import "context"

type Store interface {
	SubmitIdentity(context.Context, IdentityVerificationInput) (*OwnerVerification, error)
	OwnerStatus(context.Context, string) ([]OwnerVerification, error)
	SubmitPropertyDocument(context.Context, PropertyDocumentInput) (*PropertyDocument, error)
	OwnerPropertyDocuments(context.Context, string, string) ([]PropertyDocument, error)
	PublicTrustScore(context.Context, string) (*TrustScore, error)
	ReviewQueue(context.Context) (*ReviewQueue, error)
	AdminReview(context.Context, string, string, bool, string) error
}
type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }
func (s *Service) SubmitIdentity(ctx context.Context, input IdentityVerificationInput) (*OwnerVerification, error) {
	return s.store.SubmitIdentity(ctx, input)
}
func (s *Service) OwnerStatus(ctx context.Context, id string) ([]OwnerVerification, error) {
	return s.store.OwnerStatus(ctx, id)
}
func (s *Service) SubmitPropertyDocument(ctx context.Context, input PropertyDocumentInput) (*PropertyDocument, error) {
	return s.store.SubmitPropertyDocument(ctx, input)
}
func (s *Service) OwnerPropertyDocuments(ctx context.Context, ownerID, propertyID string) ([]PropertyDocument, error) {
	return s.store.OwnerPropertyDocuments(ctx, ownerID, propertyID)
}
func (s *Service) PublicTrustScore(ctx context.Context, id string) (*TrustScore, error) {
	return s.store.PublicTrustScore(ctx, id)
}
func (s *Service) ReviewQueue(ctx context.Context) (*ReviewQueue, error) {
	return s.store.ReviewQueue(ctx)
}
func (s *Service) Approve(ctx context.Context, adminID, itemID string) error {
	return s.store.AdminReview(ctx, adminID, itemID, true, "")
}
func (s *Service) Reject(ctx context.Context, adminID, itemID, reason string) error {
	return s.store.AdminReview(ctx, adminID, itemID, false, reason)
}
