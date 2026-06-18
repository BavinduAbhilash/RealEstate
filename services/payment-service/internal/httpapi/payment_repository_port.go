package httpapi

import (
	"context"

	"github.com/cryptogate/realestate/services/payment-service/internal/repository"
)

type PaymentRepository interface {
	CreateOrder(ctx context.Context, input repository.CreateOrderInput) (*repository.PaymentOrder, error)
	GetUserOrder(ctx context.Context, userID string, orderID string) (*repository.PaymentOrder, error)
	ListUserInvoices(ctx context.Context, userID string) ([]repository.Invoice, error)
	RecordWebhookSuccess(ctx context.Context, input repository.WebhookSuccessInput) (*repository.WebhookResult, error)
	RecordWebhookFailure(ctx context.Context, input repository.WebhookFailureInput) (*repository.WebhookResult, error)
}
