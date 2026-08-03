package handlers

import (
	tasklogic "github.com/cryptogate/realestate/services/user-service/internal/logic/auth_users"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/user-service/internal/api/shared"
)

type Handler struct{ users *tasklogic.AuthUsersLogic }

func New(service *tasklogic.AuthUsersLogic) *Handler { return &Handler{users: service} }

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	identity := shared.Identity(r)
	if identity.ProviderUID != "" {
		user, err := h.users.UpsertUser(r.Context(), identity)
		if err != nil {
			shared.WriteStoreError(w, r, err, "user upsert failed")
			return
		}
		response.Write(w, r, http.StatusOK, user)
		return
	}
	id, ok := shared.RequireUser(w, r)
	if !ok {
		return
	}
	user, err := h.users.GetUser(r.Context(), id)
	if err != nil {
		shared.WriteStoreError(w, r, err, "user lookup failed")
		return
	}
	response.Write(w, r, http.StatusOK, user)
}

func (h *Handler) Upsert(w http.ResponseWriter, r *http.Request) {
	identity := shared.Identity(r)
	if identity.ProviderUID == "" {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "X-Provider-UID header required", nil)
		return
	}
	user, err := h.users.UpsertUser(r.Context(), identity)
	if err != nil {
		shared.WriteStoreError(w, r, err, "user upsert failed")
		return
	}
	response.Write(w, r, http.StatusOK, user)
}
