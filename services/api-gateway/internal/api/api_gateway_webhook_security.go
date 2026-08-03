package api

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

func (api *API) requireWebhookSignature(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(api.webhookSecret) == 0 {
			if api.environment == "" || api.environment == "local" || api.environment == "test" {
				next.ServeHTTP(w, r)
				return
			}
			response.WriteError(w, r, http.StatusServiceUnavailable, "WEBHOOK_SECURITY_MISCONFIGURED", "webhook verification is unavailable", nil)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				response.WriteError(w, r, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "request body exceeds route limit", nil)
				return
			}
			response.WriteError(w, r, http.StatusBadRequest, "INVALID_WEBHOOK_BODY", "could not read webhook body", nil)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))

		timestamp, err := strconv.ParseInt(strings.TrimSpace(r.Header.Get("X-Webhook-Timestamp")), 10, 64)
		if err != nil || timestamp <= 0 {
			response.WriteError(w, r, http.StatusUnauthorized, "INVALID_WEBHOOK_SIGNATURE", "valid webhook timestamp and signature required", nil)
			return
		}
		age := time.Since(time.Unix(timestamp, 0))
		if age < -api.webhookTolerance || age > api.webhookTolerance {
			response.WriteError(w, r, http.StatusUnauthorized, "STALE_WEBHOOK", "webhook timestamp is outside the replay window", nil)
			return
		}

		provided := strings.TrimPrefix(strings.TrimSpace(r.Header.Get("X-Webhook-Signature")), "sha256=")
		providedMAC, err := hex.DecodeString(provided)
		if err != nil {
			response.WriteError(w, r, http.StatusUnauthorized, "INVALID_WEBHOOK_SIGNATURE", "valid webhook timestamp and signature required", nil)
			return
		}
		mac := hmac.New(sha256.New, api.webhookSecret)
		_, _ = mac.Write([]byte(strconv.FormatInt(timestamp, 10)))
		_, _ = mac.Write([]byte("."))
		_, _ = mac.Write(body)
		if !hmac.Equal(providedMAC, mac.Sum(nil)) {
			response.WriteError(w, r, http.StatusUnauthorized, "INVALID_WEBHOOK_SIGNATURE", "valid webhook timestamp and signature required", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}
