package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/payment-service/internal/api/owner_payment_orders/dto"
	"github.com/cryptogate/realestate/services/payment-service/internal/api/shared"
	tasklogic "github.com/cryptogate/realestate/services/payment-service/internal/logic/owner_payment_orders"
	logic "github.com/cryptogate/realestate/services/payment-service/internal/logic/payments"
	"net/http"
)

type Handler struct {
	payments *tasklogic.OwnerPaymentOrdersLogic
}

func New(s *tasklogic.OwnerPaymentOrdersLogic) *Handler { return &Handler{payments: s} }
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	var req dto.CreateRequest
	if err := shared.DecodeJSON(r, &req); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	order, err := h.payments.CreateOrder(r.Context(), req.Input(userID, r.Header.Get("Idempotency-Key")))
	if err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, order)
}
func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	order := h.ownerOrder(w, r)
	if order != nil {
		response.Write(w, r, http.StatusOK, order)
	}
}
func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	order := h.ownerOrder(w, r)
	if order == nil {
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"provider": order.Provider, "provider_order_id": order.ProviderOrderID, "checkout_url": "https://payments.example.com/mock-checkout/" + order.ID, "status": order.Status})
}
func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	order := h.ownerOrder(w, r)
	if order != nil {
		response.Write(w, r, http.StatusOK, map[string]string{"id": order.ID, "status": order.Status})
	}
}
func (h *Handler) ownerOrder(w http.ResponseWriter, r *http.Request) *logic.PaymentOrder {
	userID, ok := requireUser(w, r)
	if !ok {
		return nil
	}
	order, err := h.payments.GetUserOrder(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "payment order not found")
		return nil
	}
	return order
}
func requireUser(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := shared.UserID(r)
	if id == "" {
		shared.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return "", false
	}
	return id, true
}
