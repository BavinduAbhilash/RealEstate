package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/admin-service/internal/repository"
)

func (api *API) handleListPayments(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	items, err := api.repo.ListPayments(r.Context())
	if err != nil {
		writeRepositoryError(w, r, err, "payment list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) handleRefundPayment(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	var request refundRequest
	if err := decodeJSON(r, &request); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	refund, err := api.repo.RefundPayment(r.Context(), repository.RefundInput{Actor: actor, PaymentOrderID: r.PathValue("id"), Amount: request.Amount, Reason: request.Reason})
	if err != nil {
		writeRepositoryError(w, r, err, "payment refund failed")
		return
	}
	response.Write(w, r, http.StatusCreated, refund)
}

func (api *API) handleCreditOwner(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	var request creditRequest
	if err := decodeJSON(r, &request); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	credit, err := api.repo.CreditOwner(r.Context(), repository.CreditInput{Actor: actor, PaymentOrderID: r.PathValue("id"), Amount: request.Amount, Reason: request.Reason})
	if err != nil {
		writeRepositoryError(w, r, err, "owner credit failed")
		return
	}
	response.Write(w, r, http.StatusCreated, credit)
}
