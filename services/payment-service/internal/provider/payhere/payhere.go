package payhere

import (
	"context"
	"errors"

	"github.com/cryptogate/realestate/services/payment-service/internal/provider"
)

type Provider struct {
	MerchantID string
	Secret     string
	BaseURL    string
}

func (p Provider) CreateCheckoutSession(ctx context.Context, input provider.CreateCheckoutInput) (*provider.CheckoutSession, error) {
	_, _, _ = ctx, input, p
	return nil, errors.New("PayHere provider is not configured yet")
}

func (p Provider) VerifyWebhook(ctx context.Context, payload []byte, signature string) (*provider.PaymentWebhookEvent, error) {
	_, _, _, _ = ctx, payload, signature, p
	return nil, errors.New("PayHere provider is not configured yet")
}

func (p Provider) RefundPayment(ctx context.Context, input provider.RefundInput) (*provider.RefundResult, error) {
	_, _, _ = ctx, input, p
	return nil, errors.New("PayHere provider is not configured yet")
}

func (p Provider) GetPaymentStatus(ctx context.Context, providerPaymentID string) (*provider.PaymentStatus, error) {
	_, _, _ = ctx, providerPaymentID, p
	return nil, errors.New("PayHere provider is not configured yet")
}
