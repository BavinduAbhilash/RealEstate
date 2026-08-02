package routes

import (
	"github.com/cryptogate/realestate/services/notification-service/internal/api/process_notifications/handlers"
	"net/http"
)

func Register(m *http.ServeMux, h *handlers.Handler) {
	m.HandleFunc("POST /v1/notifications/process-once", h.Process)
}
