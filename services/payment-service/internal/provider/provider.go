package provider

import "context"

type CreateCheckoutInput struct {
	OrderID     string
	UserID      string
	Amount      string
	Currency    string
	SuccessURL  string
	CancelURL   string
	Description string
}

type CheckoutSession struct {
	Provider        string
	ProviderOrderID string
	RedirectURL     string
	Status          string
}

type PaymentWebhookEvent struct {
	Provider          string
	ProviderEventID   string
	ProviderPaymentID string
	OrderID           string
	Status            string
	RawPayload        []byte
}

type RefundInput struct {
	PaymentOrderID string
	Amount         string
	Currency       string
	Reason         string
}

type RefundResult struct {
	ProviderRefundID string
	Status           string
}

type PaymentStatus struct {
	ProviderPaymentID string
	Status            string
}

type PaymentProvider interface {
	CreateCheckoutSession(ctx context.Context, input CreateCheckoutInput) (*CheckoutSession, error)
	VerifyWebhook(ctx context.Context, payload []byte, signature string) (*PaymentWebhookEvent, error)
	RefundPayment(ctx context.Context, input RefundInput) (*RefundResult, error)
	GetPaymentStatus(ctx context.Context, providerPaymentID string) (*PaymentStatus, error)
}
