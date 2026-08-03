package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	verificationapi "github.com/cryptogate/realestate/services/verification-service/internal/api"
	"github.com/cryptogate/realestate/services/verification-service/internal/composition"
	verificationdb "github.com/cryptogate/realestate/services/verification-service/internal/db/queries/verification"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("verification-service", 8091, "VERIFICATION_DATABASE_URL")
	var api *verificationapi.API
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.ConfigFromEnv(cfg.DatabaseURL))
		if err != nil {
			log.Fatalf("open verification database: %v", err)
		}
		defer db.Close()
		api = composition.ComposeVerificationAPISlices(verificationdb.NewPostgresVerificationRepository(db, events.NewPostgresOutbox(db)))
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux, api)
	}); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux, api *verificationapi.API) {
	mux.HandleFunc("GET /v1/verification/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "verification-service", "status": "ok"})
	})
	if api != nil {
		api.RegisterRoutes(mux)
	}
}
