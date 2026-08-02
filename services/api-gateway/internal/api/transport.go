package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/cryptogate/realestate/packages/go-common/response"
	systemdto "github.com/cryptogate/realestate/services/api-gateway/internal/api/system/dto"
	gatewayauth "github.com/cryptogate/realestate/services/api-gateway/internal/auth"
	"github.com/cryptogate/realestate/services/api-gateway/internal/middleware"
)

func (api *API) HandleHealth(w http.ResponseWriter, r *http.Request) {
	response.Write(w, r, http.StatusOK, systemdto.HealthResponse{Service: "api-gateway", Status: "ok"})
}

func (api *API) HandleMe(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	response.Write(w, r, http.StatusOK, principal)
}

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

func currentPrincipal(r *http.Request) *gatewayauth.Principal {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	return principal
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func writeDomainError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errNotFound):
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "resource not found", nil)
	case errors.Is(err, errForbidden):
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
	case errors.Is(err, errValidation):
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "request validation failed", nil)
	case errors.Is(err, errConflict):
		response.WriteError(w, r, http.StatusConflict, "CONFLICT", "resource conflict", nil)
	default:
		response.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "unexpected backend error", nil)
	}
}
