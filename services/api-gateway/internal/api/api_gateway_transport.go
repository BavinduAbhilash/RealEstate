package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/cryptogate/realestate/packages/go-common/response"
	gatewayauth "github.com/cryptogate/realestate/services/api-gateway/internal/auth"
	"github.com/cryptogate/realestate/services/api-gateway/internal/middleware"
)

func (api *API) requireAny(next http.Handler) http.Handler {
	return api.requireRoles(nil, next)
}

func (api *API) requireOwner(next http.Handler) http.Handler {
	return api.requireRoles([]string{"OWNER"}, next)
}

func (api *API) requireAdmin(next http.Handler) http.Handler {
	return api.requireRoles([]string{"ADMIN", "SUPER_ADMIN"}, next)
}

func (api *API) requireRoles(roles []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, err := api.principalFromRequest(r)
		if err != nil {
			response.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "valid auth token required", nil)
			return
		}
		if len(roles) > 0 && !hasAnyRole(principal.Roles, roles) {
			response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "required role missing", map[string]any{"required_roles": roles})
			return
		}
		ctx := context.WithValue(r.Context(), middleware.PrincipalContextKey, principal)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (api *API) principalFromRequest(r *http.Request) (*gatewayauth.Principal, error) {
	token := strings.TrimSpace(r.Header.Get("Authorization"))
	token = strings.TrimSpace(strings.TrimPrefix(token, "Bearer "))
	return api.verifier.VerifyIDToken(r.Context(), token)
}

func hasAnyRole(actual []string, required []string) bool {
	for _, owned := range actual {
		for _, needed := range required {
			if owned == needed {
				return true
			}
		}
	}
	return false
}
