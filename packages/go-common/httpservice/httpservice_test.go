package httpservice

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestIDMiddlewarePreservesProvidedRequestID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("X-Request-ID", "request-123")
	rr := httptest.NewRecorder()

	requestIDMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Request-ID"); got != "request-123" {
			t.Fatalf("request id on request = %q", got)
		}
	})).ServeHTTP(rr, req)

	if got := rr.Header().Get("X-Request-ID"); got != "request-123" {
		t.Fatalf("request id on response = %q", got)
	}
}

func TestRequestIDMiddlewareCreatesMissingRequestID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()

	requestIDMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Request-ID"); got == "" {
			t.Fatal("request id was not generated")
		}
	})).ServeHTTP(rr, req)

	if got := rr.Header().Get("X-Request-ID"); got == "" {
		t.Fatal("response request id was not generated")
	}
}
