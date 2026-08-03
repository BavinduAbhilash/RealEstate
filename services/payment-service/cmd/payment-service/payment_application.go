package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	paymentapi "github.com/cryptogate/realestate/services/payment-service/internal/api"
	"github.com/cryptogate/realestate/services/payment-service/internal/composition"
	paymentdb "github.com/cryptogate/realestate/services/payment-service/internal/db/queries/payments"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("payment-service", 8090, "PAYMENT_DATABASE_URL")
	var api *paymentapi.API
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.ConfigFromEnv(cfg.DatabaseURL))
		if err != nil {
			log.Fatalf("open payment database: %v", err)
		}
		defer db.Close()
		api = composition.ComposePaymentAPISlices(paymentdb.NewPostgresPaymentRepository(db, events.NewPostgresOutbox(db)))
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux, api)
	}); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux, api *paymentapi.API) {
	mux.HandleFunc("GET /v1/payments/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "payment-service", "status": "ok"})
	})
	if api != nil {
		api.RegisterRoutes(mux)
	}
}
