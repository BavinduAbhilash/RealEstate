package shared

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

func DecodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	response.WriteError(w, r, status, code, message, nil)
}

func UserID(r *http.Request) string { return strings.TrimSpace(r.Header.Get("X-User-ID")) }

func IsAdmin(r *http.Request) bool {
	role := strings.TrimSpace(r.Header.Get("X-Role"))
	return role == "ADMIN" || role == "SUPER_ADMIN"
}
