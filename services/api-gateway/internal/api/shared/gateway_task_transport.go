package shared

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	gatewayauth "github.com/cryptogate/realestate/services/api-gateway/internal/auth"
	gatewaylogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"
	"github.com/cryptogate/realestate/services/api-gateway/internal/middleware"
)

// CurrentPrincipal returns the authenticated caller installed by gateway policy middleware.
func CurrentPrincipal(r *http.Request) *gatewayauth.Principal {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	return principal
}

// DecodeJSON applies the gateway's strict request-body contract.
func DecodeJSON(r *http.Request, destination any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(destination)
}

// WriteDomainError maps gateway domain failures to the public error contract.
func WriteDomainError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, gatewaylogic.ErrNotFound):
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "resource not found", nil)
	case errors.Is(err, gatewaylogic.ErrForbidden):
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
	case errors.Is(err, gatewaylogic.ErrValidation):
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "request validation failed", nil)
	case errors.Is(err, gatewaylogic.ErrConflict):
		response.WriteError(w, r, http.StatusConflict, "CONFLICT", "resource conflict", nil)
	default:
		response.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "unexpected backend error", nil)
	}
}
