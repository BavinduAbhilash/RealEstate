package payments

import "context"

type Store interface {
	CreateOrder(context.Context, CreateOrderInput) (*PaymentOrder, error)
	GetUserOrder(context.Context, string, string) (*PaymentOrder, error)
	ListUserInvoices(context.Context, string) ([]Invoice, error)
	RecordWebhookSuccess(context.Context, WebhookSuccessInput) (*WebhookResult, error)
	RecordWebhookFailure(context.Context, WebhookFailureInput) (*WebhookResult, error)
}
type PaymentUseCases struct{ store Store }

func NewPaymentUseCases(store Store) *PaymentUseCases { return &PaymentUseCases{store: store} }
func (s *PaymentUseCases) CreateOrder(ctx context.Context, input CreateOrderInput) (*PaymentOrder, error) {
	return s.store.CreateOrder(ctx, input)
}
func (s *PaymentUseCases) GetUserOrder(ctx context.Context, userID, orderID string) (*PaymentOrder, error) {
	return s.store.GetUserOrder(ctx, userID, orderID)
}
func (s *PaymentUseCases) ListUserInvoices(ctx context.Context, userID string) ([]Invoice, error) {
	return s.store.ListUserInvoices(ctx, userID)
}
func (s *PaymentUseCases) RecordWebhookSuccess(ctx context.Context, input WebhookSuccessInput) (*WebhookResult, error) {
	return s.store.RecordWebhookSuccess(ctx, input)
}
func (s *PaymentUseCases) RecordWebhookFailure(ctx context.Context, input WebhookFailureInput) (*WebhookResult, error) {
	return s.store.RecordWebhookFailure(ctx, input)
}
