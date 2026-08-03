package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/admin-service/internal/api/admin_payments/dto"
	"github.com/cryptogate/realestate/services/admin-service/internal/api/shared"
	logic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin"
	tasklogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_payments"
	"net/http"
)

type Handler struct{ admin *tasklogic.AdminPaymentsLogic }

func New(s *tasklogic.AdminPaymentsLogic) *Handler { return &Handler{admin: s} }
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := shared.RequireAdmin(w, r); !ok {
		return
	}
	items, err := h.admin.ListPayments(r.Context())
	if err != nil {
		shared.WriteStoreError(w, r, err, "payment list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}
func (h *Handler) Refund(w http.ResponseWriter, r *http.Request) {
	actor, ok := shared.RequireAdmin(w, r)
	if !ok {
		return
	}
	var req dto.RefundRequest
	if err := shared.DecodeJSON(r, &req); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	item, err := h.admin.RefundPayment(r.Context(), logic.RefundInput{Actor: actor, PaymentOrderID: r.PathValue("id"), Amount: req.Amount, Reason: req.Reason})
	if err != nil {
		shared.WriteStoreError(w, r, err, "payment refund failed")
		return
	}
	response.Write(w, r, http.StatusCreated, item)
}
func (h *Handler) Credit(w http.ResponseWriter, r *http.Request) {
	actor, ok := shared.RequireAdmin(w, r)
	if !ok {
		return
	}
	var req dto.CreditRequest
	if err := shared.DecodeJSON(r, &req); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	item, err := h.admin.CreditOwner(r.Context(), logic.CreditInput{Actor: actor, PaymentOrderID: r.PathValue("id"), Amount: req.Amount, Reason: req.Reason})
	if err != nil {
		shared.WriteStoreError(w, r, err, "owner credit failed")
		return
	}
	response.Write(w, r, http.StatusCreated, item)
}
