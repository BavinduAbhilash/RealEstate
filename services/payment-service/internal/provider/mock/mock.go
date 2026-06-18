package mock

import (
	"context"
	"fmt"

	"github.com/cryptogate/realestate/services/payment-service/internal/provider"
)

type Provider struct{}

func (Provider) CreateCheckoutSession(ctx context.Context, input provider.CreateCheckoutInput) (*provider.CheckoutSession, error) {
	_ = ctx
	return &provider.CheckoutSession{
		Provider:        "mock",
		ProviderOrderID: "mock-order-" + input.OrderID,
		RedirectURL:     fmt.Sprintf("http://localhost:8080/mock-payments/%s", input.OrderID),
		Status:          "payment_pending",
	}, nil
}

func (Provider) VerifyWebhook(ctx context.Context, payload []byte, signature string) (*provider.PaymentWebhookEvent, error) {
	_, _ = ctx, signature
	return &provider.PaymentWebhookEvent{
		Provider:        "mock",
		ProviderEventID: "mock-webhook",
		Status:          "payment_success",
		RawPayload:      payload,
	}, nil
}

func (Provider) RefundPayment(ctx context.Context, input provider.RefundInput) (*provider.RefundResult, error) {
	_, _ = ctx, input
	return &provider.RefundResult{ProviderRefundID: "mock-refund", Status: "refunded"}, nil
}

func (Provider) GetPaymentStatus(ctx context.Context, providerPaymentID string) (*provider.PaymentStatus, error) {
	_ = ctx
	return &provider.PaymentStatus{ProviderPaymentID: providerPaymentID, Status: "payment_success"}, nil
}
