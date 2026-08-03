package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	walkingapi "github.com/cryptogate/realestate/services/walking-point-service/internal/api"
	"github.com/cryptogate/realestate/services/walking-point-service/internal/composition"
	walkingdb "github.com/cryptogate/realestate/services/walking-point-service/internal/db/queries/tourgraph"
	"github.com/cryptogate/realestate/services/walking-point-service/internal/logic/workers"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("walking-point-service", 8086, "WALKING_POINT_DATABASE_URL")
	var app *walkingapi.API
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.ConfigFromEnv(cfg.DatabaseURL))
		if err != nil {
			log.Fatalf("open walking-point database: %v", err)
		}
		defer db.Close()
		walkingStore := walkingdb.NewPostgresWalkingRepository(db, events.NewPostgresOutbox(db))
		app = composition.ComposeWalkingPointAPISlices(walkingStore)
		walkingWorker := workers.New(
			events.NewPostgresTypedOutbox(db, []string{events.ReconstructionCompletedV1}),
			walkingStore,
		)
		go walkingWorker.Run(ctx)
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux)
		if app != nil {
			app.RegisterRoutes(mux)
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
