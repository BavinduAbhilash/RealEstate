package httpapi

import (
	"net/http"
	"strings"
)

func userIDFromHeader(r *http.Request) string {
	return strings.TrimSpace(r.Header.Get("X-User-ID"))
}
