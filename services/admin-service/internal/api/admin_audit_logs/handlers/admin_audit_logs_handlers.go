package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/admin-service/internal/api/shared"
	tasklogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_audit_logs"
	"net/http"
)

type Handler struct {
	admin *tasklogic.AdminAuditLogsLogic
}

func New(s *tasklogic.AdminAuditLogsLogic) *Handler { return &Handler{admin: s} }
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := shared.RequireAdmin(w, r); !ok {
		return
	}
	items, err := h.admin.ListAuditLogs(r.Context())
	if err != nil {
		shared.WriteStoreError(w, r, err, "audit log list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}
