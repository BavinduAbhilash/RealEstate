package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	mockprovider "github.com/cryptogate/realestate/services/reconstruction-service/internal/provider/mock"
	"github.com/cryptogate/realestate/services/reconstruction-service/internal/repository"
	"github.com/cryptogate/realestate/services/reconstruction-service/internal/worker"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("reconstruction-service", 8085, "RECONSTRUCTION_DATABASE_URL")
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.Config{URL: cfg.DatabaseURL})
		if err != nil {
			log.Fatalf("open reconstruction database: %v", err)
		}
		defer db.Close()
		reconstructionWorker := worker.New(
			events.NewPostgresTypedOutbox(db, []string{events.PaymentSucceededV1}),
			repository.NewPostgresReconstructionRepository(db, events.NewPostgresOutbox(db), mockprovider.Provider{}),
		)
		go reconstructionWorker.Run(ctx)
	}
	if err := httpservice.Run(ctx, cfg, registerRoutes); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/reconstruction/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "reconstruction-service", "status": "ok"})
	})
}
