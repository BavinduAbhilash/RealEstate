package payments

import "context"

type Store interface {
	CreateOrder(context.Context, CreateOrderInput) (*PaymentOrder, error)
	GetUserOrder(context.Context, string, string) (*PaymentOrder, error)
	ListUserInvoices(context.Context, string) ([]Invoice, error)
	RecordWebhookSuccess(context.Context, WebhookSuccessInput) (*WebhookResult, error)
	RecordWebhookFailure(context.Context, WebhookFailureInput) (*WebhookResult, error)
}
type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }
func (s *Service) CreateOrder(ctx context.Context, input CreateOrderInput) (*PaymentOrder, error) {
	return s.store.CreateOrder(ctx, input)
}
func (s *Service) GetUserOrder(ctx context.Context, userID, orderID string) (*PaymentOrder, error) {
	return s.store.GetUserOrder(ctx, userID, orderID)
}
func (s *Service) ListUserInvoices(ctx context.Context, userID string) ([]Invoice, error) {
	return s.store.ListUserInvoices(ctx, userID)
}
func (s *Service) RecordWebhookSuccess(ctx context.Context, input WebhookSuccessInput) (*WebhookResult, error) {
	return s.store.RecordWebhookSuccess(ctx, input)
}
func (s *Service) RecordWebhookFailure(ctx context.Context, input WebhookFailureInput) (*WebhookResult, error) {
	return s.store.RecordWebhookFailure(ctx, input)
}
