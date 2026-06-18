package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/user-service/internal/repository"
)

type ownerProfileRequest struct {
	FullName          string `json:"full_name"`
	PreferredLanguage string `json:"preferred_language"`
}

type buyerProfileRequest struct {
	PreferredLocations []string `json:"preferred_locations"`
	BudgetMinLKR       float64  `json:"budget_min_lkr"`
	BudgetMaxLKR       float64  `json:"budget_max_lkr"`
}

type roleRequest struct {
	Role string `json:"role"`
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func userIDFromHeader(r *http.Request) string {
	return strings.TrimSpace(r.Header.Get("X-User-ID"))
}

func rolesFromHeader(r *http.Request) []string {
	raw := strings.TrimSpace(r.Header.Get("X-Role"))
	if raw == "" {
		raw = strings.TrimSpace(r.Header.Get("X-Roles"))
	}
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	roles := make([]string, 0, len(parts))
	for _, part := range parts {
		role := strings.TrimSpace(part)
		if role != "" {
			roles = append(roles, role)
		}
	}
	return roles
}

func identityFromHeaders(r *http.Request) repository.AuthIdentity {
	return repository.AuthIdentity{
		UserID:       userIDFromHeader(r),
		ProviderUID:  strings.TrimSpace(r.Header.Get("X-Provider-UID")),
		AuthProvider: strings.TrimSpace(r.Header.Get("X-Auth-Provider")),
		Email:        strings.TrimSpace(r.Header.Get("X-Email")),
		Phone:        strings.TrimSpace(r.Header.Get("X-Phone")),
		DisplayName:  strings.TrimSpace(r.Header.Get("X-Display-Name")),
		Roles:        rolesFromHeader(r),
	}
}

func requireUser(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID := userIDFromHeader(r)
	if userID == "" {
		response.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required", nil)
		return "", false
	}
	return userID, true
}

func requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	for _, role := range rolesFromHeader(r) {
		if role == "ADMIN" || role == "SUPER_ADMIN" {
			return true
		}
	}
	response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "admin role required", nil)
	return false
}

func writeRepositoryError(w http.ResponseWriter, r *http.Request, err error, fallback string) {
	if errors.Is(err, sql.ErrNoRows) {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "resource not found", nil)
		return
	}
	response.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", fallback, nil)
}
