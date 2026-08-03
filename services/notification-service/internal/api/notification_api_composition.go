package api

import (
	"github.com/cryptogate/realestate/services/notification-service/internal/api/process_notifications/handlers"
	"github.com/cryptogate/realestate/services/notification-service/internal/api/process_notifications/routes"
	tasklogic "github.com/cryptogate/realestate/services/notification-service/internal/logic/process_notifications"
	"net/http"
)

type API struct{ process *handlers.Handler }

func New(processor *tasklogic.ProcessNotificationsLogic) *API {
	return &API{process: handlers.New(processor)}
}
func (a *API) RegisterRoutes(m *http.ServeMux) { routes.Register(m, a.process) }
