package httpapi

import "net/http"

type API struct {
	repo PaymentRepository
}

func New(repo PaymentRepository) *API {
	return &API{repo: repo}
}

func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/payments/orders", api.handleOwnerCreatePaymentOrder)
	mux.HandleFunc("GET /v1/payments/orders/{id}", api.handleOwnerGetPaymentOrder)
	mux.HandleFunc("POST /v1/payments/orders/{id}/checkout", api.handleOwnerCheckout)
	mux.HandleFunc("GET /v1/payments/orders/{id}/status", api.handleOwnerPaymentStatus)
	mux.HandleFunc("GET /v1/invoices", api.handleOwnerInvoices)
	mux.HandleFunc("POST /v1/owner/payments/orders", api.handleOwnerCreatePaymentOrder)
	mux.HandleFunc("GET /v1/owner/payments/orders/{id}", api.handleOwnerGetPaymentOrder)
	mux.HandleFunc("POST /v1/owner/payments/orders/{id}/checkout", api.handleOwnerCheckout)
	mux.HandleFunc("GET /v1/owner/payments/orders/{id}/status", api.handleOwnerPaymentStatus)
	mux.HandleFunc("GET /v1/owner/invoices", api.handleOwnerInvoices)
	mux.HandleFunc("POST /v1/webhooks/mock-payment", api.handleMockPaymentWebhook)
}
