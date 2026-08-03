package api

import (
	"net/http"
	"strings"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

const (
	minIdempotencyKeyLength = 16
	maxIdempotencyKeyLength = 128
)

func requireIdempotencyKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Idempotency-Key")
		if key == "" {
			response.WriteError(w, r, http.StatusBadRequest, "IDEMPOTENCY_KEY_REQUIRED", "Idempotency-Key header is required", nil)
			return
		}
		if !validIdempotencyKey(key) {
			response.WriteError(w, r, http.StatusBadRequest, "IDEMPOTENCY_KEY_INVALID", "Idempotency-Key must contain 16 to 128 URL-safe characters", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func validIdempotencyKey(key string) bool {
	if len(key) < minIdempotencyKeyLength || len(key) > maxIdempotencyKeyLength || key != strings.TrimSpace(key) {
		return false
	}
	for _, character := range key {
		if (character >= 'a' && character <= 'z') ||
			(character >= 'A' && character <= 'Z') ||
			(character >= '0' && character <= '9') ||
			character == '-' || character == '_' || character == '.' || character == ':' {
			continue
		}
		return false
	}
	return true
}
