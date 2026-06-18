package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/httpservice"
)

func main() {
	cfg := httpservice.ConfigFromEnv("billing-service", 8096, "BILLING_DATABASE_URL")
	if err := httpservice.Run(context.Background(), cfg, registerRoutes); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/billing/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "billing-service", "status": "ok"})
	})
}
