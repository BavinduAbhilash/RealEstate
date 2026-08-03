package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	repository "github.com/cryptogate/realestate/services/payment-service/internal/logic/payments"
)

type fakePaymentRepository struct {
	createInput repository.CreateOrderInput
	getUser     string
	getID       string
	webhook     repository.WebhookSuccessInput
	failure     repository.WebhookFailureInput
}

func (f *fakePaymentRepository) CreateOrder(ctx context.Context, input repository.CreateOrderInput) (*repository.PaymentOrder, error) {
	f.createInput = input
	return &repository.PaymentOrder{ID: "order-1", UserID: input.UserID, Purpose: input.Purpose, Amount: input.Amount, Currency: "LKR", Status: "payment_pending", Provider: "mock", ProviderOrderID: "mock-order-1"}, nil
}

func (f *fakePaymentRepository) GetUserOrder(ctx context.Context, userID string, orderID string) (*repository.PaymentOrder, error) {
	f.getUser = userID
	f.getID = orderID
	return &repository.PaymentOrder{ID: orderID, UserID: userID, Purpose: "ai_tour", Status: "payment_pending", Provider: "mock", ProviderOrderID: "mock-order-1"}, nil
}

func (f *fakePaymentRepository) ListUserInvoices(ctx context.Context, userID string) ([]repository.Invoice, error) {
	f.getUser = userID
	return []repository.Invoice{{ID: "invoice-1", UserID: userID, InvoiceNumber: "INV-1", Status: "paid"}}, nil
}

func (f *fakePaymentRepository) RecordWebhookSuccess(ctx context.Context, input repository.WebhookSuccessInput) (*repository.WebhookResult, error) {
	f.webhook = input
	return &repository.WebhookResult{Order: repository.PaymentOrder{ID: input.OrderID, Status: "payment_success"}}, nil
}

func (f *fakePaymentRepository) RecordWebhookFailure(ctx context.Context, input repository.WebhookFailureInput) (*repository.WebhookResult, error) {
	f.failure = input
	return &repository.WebhookResult{Order: repository.PaymentOrder{ID: input.OrderID, Status: "payment_failed"}}, nil
}

func TestOwnerInvoicesUsesOwnerHeader(t *testing.T) {
	repo := &fakePaymentRepository{}
	mux := http.NewServeMux()
	ComposePaymentAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/owner/invoices", nil)
	req.Header.Set("X-User-ID", "owner-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.getUser != "owner-1" {
		t.Fatalf("invoice user = %s", repo.getUser)
	}
}

func TestCreatePaymentOrderRequiresOwnerHeaderAndIdempotency(t *testing.T) {
	repo := &fakePaymentRepository{}
	mux := http.NewServeMux()
	ComposePaymentAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/payments/orders", strings.NewReader(`{"purpose":"ai_tour","amount":25000}`))
	req.Header.Set("X-User-ID", "owner-1")
	req.Header.Set("Idempotency-Key", "idem-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.createInput.UserID != "owner-1" || repo.createInput.IdempotencyKey != "idem-1" {
		t.Fatalf("create input = %#v", repo.createInput)
	}
}

func TestMockWebhookDoesNotNeedOwnerHeader(t *testing.T) {
	repo := &fakePaymentRepository{}
	mux := http.NewServeMux()
	ComposePaymentAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/webhooks/mock-payment", strings.NewReader(`{"provider_event_id":"evt-1","provider_payment_id":"pay-1","order_id":"order-1","status":"success"}`))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.webhook.Provider != "mock" || repo.webhook.OrderID != "order-1" {
		t.Fatalf("webhook input = %#v", repo.webhook)
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/webhooks/mock-payment", strings.NewReader(`{"provider_event_id":"evt-2","provider_payment_id":"pay-2","order_id":"order-2","status":"payment_failed","failure_reason":"insufficient funds"}`))
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("failure status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.failure.Provider != "mock" || repo.failure.OrderID != "order-2" || repo.failure.FailureReason != "insufficient funds" {
		t.Fatalf("failure input = %#v", repo.failure)
	}
}
