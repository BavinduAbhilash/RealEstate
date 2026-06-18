package response

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type Error struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

type Envelope struct {
	Success   bool   `json:"success"`
	Data      any    `json:"data"`
	Error     *Error `json:"error"`
	RequestID string `json:"request_id"`
}

func Write(w http.ResponseWriter, r *http.Request, status int, data any) {
	requestID := requestIDFrom(r)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{
		Success:   status < http.StatusBadRequest,
		Data:      data,
		Error:     nil,
		RequestID: requestID,
	})
}

func WriteError(w http.ResponseWriter, r *http.Request, status int, code string, message string, details map[string]any) {
	requestID := requestIDFrom(r)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", requestID)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{
		Success: false,
		Data:    nil,
		Error: &Error{
			Code:    code,
			Message: message,
			Details: details,
		},
		RequestID: requestID,
	})
}

func requestIDFrom(r *http.Request) string {
	if r != nil {
		if requestID := r.Header.Get("X-Request-ID"); requestID != "" {
			return requestID
		}
	}
	return uuid.NewString()
}
