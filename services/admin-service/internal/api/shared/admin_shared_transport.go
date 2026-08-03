package shared

import (
	"encoding/json"
	"github.com/cryptogate/realestate/packages/go-common/response"
	logic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin"
	"net"
	"net/http"
	"strings"
)

func DecodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(dst)
}
func RequireAdmin(w http.ResponseWriter, r *http.Request) (logic.ActorContext, bool) {
	role := strings.TrimSpace(r.Header.Get("X-Role"))
	userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
	if (role != "ADMIN" && role != "SUPER_ADMIN") || userID == "" {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "admin role required", nil)
		return logic.ActorContext{}, false
	}
	return logic.ActorContext{AdminUserID: userID, IPAddress: clientIP(r), UserAgent: r.UserAgent()}, true
}
func clientIP(r *http.Request) string {
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		return strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
func WriteStoreError(w http.ResponseWriter, r *http.Request, err error, fallback string) {
	if err == nil {
		return
	}
	if logic.IsNotFound(err) {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "resource not found", nil)
		return
	}
	response.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", fallback, nil)
}
