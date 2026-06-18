package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func writeServiceError(w http.ResponseWriter, r *http.Request, status int, code string, message string) {
	response.WriteError(w, r, status, code, message, nil)
}
