package routes

import (
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/routepolicy"
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/system/handlers"
	"net/http"
)

func Catalog(h *handlers.SystemHandlers) []routepolicy.Route {
	return []routepolicy.Route{routepolicy.New("health.legacy", http.MethodGet, "/health", "api-gateway", routepolicy.AuthPublic, routepolicy.TrafficHealth, h.Health), routepolicy.New("health.v1", http.MethodGet, "/v1/health", "api-gateway", routepolicy.AuthPublic, routepolicy.TrafficHealth, h.Health), routepolicy.New("identity.me", http.MethodGet, "/v1/me", "user-service", routepolicy.AuthAny, routepolicy.TrafficOwnerRead, h.Me)}
}
