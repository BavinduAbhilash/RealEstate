package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/user-service/internal/api/buyer_profiles/dto"
	"github.com/cryptogate/realestate/services/user-service/internal/api/shared"
	tasklogic "github.com/cryptogate/realestate/services/user-service/internal/logic/buyer_profiles"
	"net/http"
)

type Handler struct{ users *tasklogic.BuyerProfilesLogic }

func New(s *tasklogic.BuyerProfilesLogic) *Handler { return &Handler{users: s} }
func (h *Handler) Upsert(w http.ResponseWriter, r *http.Request) {
	id, ok := shared.RequireUser(w, r)
	if !ok {
		return
	}
	var request dto.UpsertRequest
	if err := shared.DecodeJSON(r, &request); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	item, err := h.users.UpsertBuyerProfile(r.Context(), request.Input(id))
	if err != nil {
		shared.WriteStoreError(w, r, err, "buyer profile upsert failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := shared.RequireUser(w, r)
	if !ok {
		return
	}
	item, err := h.users.GetBuyerProfile(r.Context(), id)
	if err != nil {
		shared.WriteStoreError(w, r, err, "buyer profile lookup failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
