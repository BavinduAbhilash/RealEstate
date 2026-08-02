package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/payment-service/internal/api/shared"
	logic "github.com/cryptogate/realestate/services/payment-service/internal/logic/payments"
	"net/http"
)

type Handler struct{ payments *logic.Service }

func New(s *logic.Service) *Handler { return &Handler{payments: s} }
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	id := shared.UserID(r)
	if id == "" {
		shared.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	items, err := h.payments.ListUserInvoices(r.Context(), id)
	if err != nil {
		shared.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "invoice list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}
