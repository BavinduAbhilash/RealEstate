package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/admin-service/internal/repository"
)

func (api *API) handleListUsers(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	items, err := api.repo.ListUsers(r.Context())
	if err != nil {
		writeRepositoryError(w, r, err, "user list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) handleSuspendUser(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	item, err := api.repo.UpdateUserStatus(r.Context(), repository.UserStatusInput{Actor: actor, UserID: r.PathValue("id"), Status: "suspended"})
	if err != nil {
		writeRepositoryError(w, r, err, "user suspension failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}

func (api *API) handleActivateUser(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	item, err := api.repo.UpdateUserStatus(r.Context(), repository.UserStatusInput{Actor: actor, UserID: r.PathValue("id"), Status: "active"})
	if err != nil {
		writeRepositoryError(w, r, err, "user activation failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}

func (api *API) handleListAuditLogs(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	items, err := api.repo.ListAuditLogs(r.Context())
	if err != nil {
		writeRepositoryError(w, r, err, "audit log list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}
