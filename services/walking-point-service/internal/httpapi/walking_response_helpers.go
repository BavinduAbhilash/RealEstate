package httpapi

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func userIDFromHeader(r *http.Request) string {
	return strings.TrimSpace(r.Header.Get("X-User-ID"))
}

func writeServiceError(w http.ResponseWriter, r *http.Request, status int, code string, message string) {
	response.WriteError(w, r, status, code, message, nil)
}

func writeRepositoryError(w http.ResponseWriter, r *http.Request, err error, fallback string) {
	if err == nil {
		return
	}
	if err == sql.ErrNoRows {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "tour graph resource not found")
		return
	}
	writeServiceError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", fallback)
}
