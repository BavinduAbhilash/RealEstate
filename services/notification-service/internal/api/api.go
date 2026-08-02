package api

import (
	"github.com/cryptogate/realestate/services/notification-service/internal/api/process_notifications/handlers"
	"github.com/cryptogate/realestate/services/notification-service/internal/api/process_notifications/routes"
	"net/http"
)

type API struct{ process *handlers.Handler }

func New(p handlers.Processor) *API            { return &API{process: handlers.New(p)} }
func (a *API) RegisterRoutes(m *http.ServeMux) { routes.Register(m, a.process) }
