package shared

import (
	"encoding/json"
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/walking-point-service/internal/logic/tourgraph"
	"net/http"
	"strings"
)

func DecodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}
func UserID(r *http.Request) string { return strings.TrimSpace(r.Header.Get("X-User-ID")) }
func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	response.WriteError(w, r, status, code, message, nil)
}
func WriteStoreError(w http.ResponseWriter, r *http.Request, err error, fallback string) {
	if tourgraph.IsNotFound(err) {
		WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour graph resource not found")
		return
	}
	if err != nil {
		WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", fallback)
	}
}
