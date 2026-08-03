package api

import "net/http"

func cachePolicy(successPolicy string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writer := &cachePolicyWriter{ResponseWriter: w, successPolicy: successPolicy}
		next.ServeHTTP(writer, r)
	})
}

type cachePolicyWriter struct {
	http.ResponseWriter
	successPolicy string
	wroteHeader   bool
}

func (w *cachePolicyWriter) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	policy := "private, no-store"
	if status >= 200 && status < 400 && w.successPolicy != "" {
		policy = w.successPolicy
	}
	w.Header().Set("Cache-Control", policy)
	w.ResponseWriter.WriteHeader(status)
}

func (w *cachePolicyWriter) Write(payload []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(payload)
}
