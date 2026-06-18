package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	"github.com/cryptogate/realestate/services/walking-point-service/internal/httpapi"
	"github.com/cryptogate/realestate/services/walking-point-service/internal/repository"
	"github.com/cryptogate/realestate/services/walking-point-service/internal/worker"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("walking-point-service", 8086, "WALKING_POINT_DATABASE_URL")
	var walkingRepo *repository.PostgresWalkingRepository
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.Config{URL: cfg.DatabaseURL})
		if err != nil {
			log.Fatalf("open walking-point database: %v", err)
		}
		defer db.Close()
		walkingRepo = repository.NewPostgresWalkingRepository(db, events.NewPostgresOutbox(db))
		walkingWorker := worker.New(
			events.NewPostgresTypedOutbox(db, []string{events.ReconstructionCompletedV1}),
			walkingRepo,
		)
		go walkingWorker.Run(ctx)
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux)
		if walkingRepo != nil {
			httpapi.New(walkingRepo).RegisterRoutes(mux)
		}
	}); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/walking-points/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "walking-point-service", "status": "ok"})
	})
}
