package httpapi

import (
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"strings"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/admin-service/internal/repository"
)

type rejectRequest struct {
	Reason string `json:"reason"`
}

type refundRequest struct {
	Amount float64 `json:"amount"`
	Reason string  `json:"reason"`
}

type creditRequest struct {
	Amount float64 `json:"amount"`
	Reason string  `json:"reason"`
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func adminActorFromRequest(r *http.Request) (repository.ActorContext, bool) {
	role := strings.TrimSpace(r.Header.Get("X-Role"))
	if role != "ADMIN" && role != "SUPER_ADMIN" {
		return repository.ActorContext{}, false
	}
	userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
	if userID == "" {
		return repository.ActorContext{}, false
	}
	return repository.ActorContext{
		AdminUserID: userID,
		IPAddress:   clientIP(r),
		UserAgent:   r.UserAgent(),
	}, true
}

func clientIP(r *http.Request) string {
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		return strings.TrimSpace(parts[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func requireAdmin(w http.ResponseWriter, r *http.Request) (repository.ActorContext, bool) {
	actor, ok := adminActorFromRequest(r)
	if !ok {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "admin role required", nil)
		return repository.ActorContext{}, false
	}
	return actor, true
}

func writeRepositoryError(w http.ResponseWriter, r *http.Request, err error, fallback string) {
	if err == nil {
		return
	}
	if err == sql.ErrNoRows {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "resource not found", nil)
		return
	}
	response.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", fallback, nil)
}
