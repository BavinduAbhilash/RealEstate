package httpservice

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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

func TestRequestIDMiddlewareReplacesUnsafeRequestID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("X-Request-ID", "unsafe request id")
	rr := httptest.NewRecorder()

	requestIDMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})).ServeHTTP(rr, req)

	if got := rr.Header().Get("X-Request-ID"); got == "" || got == "unsafe request id" {
		t.Fatalf("unsafe request id was not replaced: %q", got)
	}
}

func TestSecurityHeadersAreApplied(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	securityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(rr, req)

	if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}
	if got := rr.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Fatalf("X-Frame-Options = %q", got)
	}
}

func TestRecoveryMiddlewareReturnsSafeEnvelope(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	req.Header.Set("X-Request-ID", "request-panic")
	rr := httptest.NewRecorder()

	recoveryMiddleware(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("secret implementation detail")
	})).ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rr.Code)
	}
	if strings.Contains(rr.Body.String(), "secret implementation detail") {
		t.Fatalf("panic detail leaked: %s", rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "request-panic") {
		t.Fatalf("request id missing: %s", rr.Body.String())
	}
}

func TestRequestLoggerObservesRecoveredStatusAndRoutePattern(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /resources/{id}", func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})
	handler := requestLogger(logger, mux, recoveryMiddleware(logger, mux))
	req := httptest.NewRequest(http.MethodGet, "/resources/123", nil)
	req.Header.Set("X-Request-ID", "request-logger")
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rr.Code)
	}
	logOutput := output.String()
	if !strings.Contains(logOutput, `"status":500`) || !strings.Contains(logOutput, `"route_pattern":"GET /resources/{id}"`) {
		t.Fatalf("request log did not capture recovered response safely: %s", logOutput)
	}
	if strings.Contains(logOutput, `"path":"/resources/123"`) {
		t.Fatalf("request log used a high-cardinality raw path: %s", logOutput)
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

func TestHTTPDefaultsBoundHeaderMemory(t *testing.T) {
	cfg := Config{}
	applyConfigDefaults(&cfg)
	if cfg.MaxHeaderBytes != 64<<10 {
		t.Fatalf("MaxHeaderBytes = %d", cfg.MaxHeaderBytes)
	}
	if cfg.ReadHeaderTimeout != 5*time.Second || cfg.WriteTimeout != 30*time.Second || cfg.ShutdownTimeout != 20*time.Second {
		t.Fatalf("unexpected HTTP defaults: %+v", cfg)
	}
}
