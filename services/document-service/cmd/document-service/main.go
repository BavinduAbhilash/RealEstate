package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/httpservice"
)

func main() {
	cfg := httpservice.ConfigFromEnv("document-service", 8095, "DOCUMENT_DATABASE_URL")
	if err := httpservice.Run(context.Background(), cfg, registerRoutes); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/documents/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "document-service", "status": "ok"})
	})
}
