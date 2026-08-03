package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/notification-service/internal/api/process_notifications/dto"
	tasklogic "github.com/cryptogate/realestate/services/notification-service/internal/logic/process_notifications"
	"net/http"
)

type Handler struct {
	processor *tasklogic.ProcessNotificationsLogic
}

func New(processor *tasklogic.ProcessNotificationsLogic) *Handler {
	return &Handler{processor: processor}
}
func (h *Handler) Process(w http.ResponseWriter, r *http.Request) {
	role := r.Header.Get("X-Role")
	if role != "ADMIN" && role != "SUPER_ADMIN" {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "admin role required", nil)
		return
	}
	if err := h.processor.ProcessOnce(r.Context()); err != nil {
		response.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "notification processing failed", nil)
		return
	}
	response.Write(w, r, http.StatusOK, dto.Response{Status: "processed"})
}
