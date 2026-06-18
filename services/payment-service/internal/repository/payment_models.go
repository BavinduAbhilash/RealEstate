package repository

import "time"

type CreateOrderInput struct {
	ID             string
	UserID         string
	PropertyID     string
	Purpose        string
	Amount         float64
	Currency       string
	Provider       string
	Metadata       map[string]any
	IdempotencyKey string
}

type PaymentOrder struct {
	ID              string
	UserID          string
	PropertyID      string
	Purpose         string
	Amount          float64
	Currency        string
	Status          string
	Provider        string
	ProviderOrderID string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type WebhookSuccessInput struct {
	Provider          string
	ProviderEventID   string
	ProviderPaymentID string
	OrderID           string
	RawPayload        map[string]any
	Signature         string
}

type WebhookFailureInput struct {
	Provider          string
	ProviderEventID   string
	ProviderPaymentID string
	OrderID           string
	FailureReason     string
	RawPayload        map[string]any
	Signature         string
}

type WebhookResult struct {
	Order     PaymentOrder
	Duplicate bool
}

type Invoice struct {
	ID            string
	UserID        string
	InvoiceNumber string
	Status        string
	TotalAmount   float64
	Currency      string
	IssuedAt      *time.Time
	PaidAt        *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
