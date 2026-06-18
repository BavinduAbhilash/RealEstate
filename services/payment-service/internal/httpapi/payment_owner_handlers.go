package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/payment-service/internal/repository"
)

type createOrderRequest struct {
	PropertyID string         `json:"property_id"`
	Purpose    string         `json:"purpose"`
	Amount     float64        `json:"amount"`
	Currency   string         `json:"currency"`
	Provider   string         `json:"provider"`
	Metadata   map[string]any `json:"metadata"`
}

func (api *API) handleOwnerCreatePaymentOrder(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromHeader(r)
	if userID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	var request createOrderRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	order, err := api.repo.CreateOrder(r.Context(), repository.CreateOrderInput{
		UserID:         userID,
		PropertyID:     request.PropertyID,
		Purpose:        request.Purpose,
		Amount:         request.Amount,
		Currency:       request.Currency,
		Provider:       request.Provider,
		Metadata:       request.Metadata,
		IdempotencyKey: r.Header.Get("Idempotency-Key"),
	})
	if err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, order)
}

func (api *API) handleOwnerGetPaymentOrder(w http.ResponseWriter, r *http.Request) {
	order := api.ownerOrder(w, r)
	if order == nil {
		return
	}
	response.Write(w, r, http.StatusOK, order)
}

func (api *API) handleOwnerCheckout(w http.ResponseWriter, r *http.Request) {
	order := api.ownerOrder(w, r)
	if order == nil {
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{
		"provider":          order.Provider,
		"provider_order_id": order.ProviderOrderID,
		"checkout_url":      "https://payments.example.com/mock-checkout/" + order.ID,
		"status":            order.Status,
	})
}

func (api *API) handleOwnerPaymentStatus(w http.ResponseWriter, r *http.Request) {
	order := api.ownerOrder(w, r)
	if order == nil {
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"id": order.ID, "status": order.Status})
}

func (api *API) handleOwnerInvoices(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromHeader(r)
	if userID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	invoices, err := api.repo.ListUserInvoices(r.Context(), userID)
	if err != nil {
		writeServiceError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "invoice list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": invoices, "total": len(invoices)})
}

func (api *API) ownerOrder(w http.ResponseWriter, r *http.Request) *repository.PaymentOrder {
	userID := userIDFromHeader(r)
	if userID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return nil
	}
	order, err := api.repo.GetUserOrder(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "payment order not found")
		return nil
	}
	return order
}
