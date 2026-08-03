package shared

import (
	"encoding/json"
	"github.com/cryptogate/realestate/packages/go-common/response"
	"net/http"
	"strings"
)

func DecodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(dst)
}
func UserID(r *http.Request) string { return strings.TrimSpace(r.Header.Get("X-User-ID")) }
func IsAdmin(r *http.Request) bool {
	role := strings.TrimSpace(r.Header.Get("X-Role"))
	return role == "ADMIN" || role == "SUPER_ADMIN"
}
func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	response.WriteError(w, r, status, code, message, nil)
}
