package shared

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/cryptogate/realestate/packages/go-common/response"
	logic "github.com/cryptogate/realestate/services/user-service/internal/logic/users"
)

func DecodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(dst)
}
func UserID(r *http.Request) string { return strings.TrimSpace(r.Header.Get("X-User-ID")) }
func Roles(r *http.Request) []string {
	raw := strings.TrimSpace(r.Header.Get("X-Role"))
	if raw == "" {
		raw = strings.TrimSpace(r.Header.Get("X-Roles"))
	}
	if raw == "" {
		return nil
	}
	values := []string{}
	for _, part := range strings.Split(raw, ",") {
		if role := strings.TrimSpace(part); role != "" {
			values = append(values, role)
		}
	}
	return values
}
func Identity(r *http.Request) logic.AuthIdentity {
	return logic.AuthIdentity{UserID: UserID(r), ProviderUID: strings.TrimSpace(r.Header.Get("X-Provider-UID")), AuthProvider: strings.TrimSpace(r.Header.Get("X-Auth-Provider")), Email: strings.TrimSpace(r.Header.Get("X-Email")), Phone: strings.TrimSpace(r.Header.Get("X-Phone")), DisplayName: strings.TrimSpace(r.Header.Get("X-Display-Name")), Roles: Roles(r)}
}
func RequireUser(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := UserID(r)
	if id == "" {
		response.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required", nil)
		return "", false
	}
	return id, true
}
func RequireAdmin(w http.ResponseWriter, r *http.Request) bool {
	for _, role := range Roles(r) {
		if role == "ADMIN" || role == "SUPER_ADMIN" {
			return true
		}
	}
	response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "admin role required", nil)
	return false
}
func WriteStoreError(w http.ResponseWriter, r *http.Request, err error, fallback string) {
	if logic.IsNotFound(err) {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "resource not found", nil)
		return
	}
	response.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", fallback, nil)
}
