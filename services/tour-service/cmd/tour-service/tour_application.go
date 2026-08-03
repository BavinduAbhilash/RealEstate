package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	tourapi "github.com/cryptogate/realestate/services/tour-service/internal/api"
	"github.com/cryptogate/realestate/services/tour-service/internal/composition"
	tourdb "github.com/cryptogate/realestate/services/tour-service/internal/db/queries/tours"
	"github.com/cryptogate/realestate/services/tour-service/internal/logic/workers"
	"github.com/cryptogate/realestate/services/tour-service/internal/quality"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("tour-service", 8084, "TOUR_DATABASE_URL")
	var api *tourapi.API
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.ConfigFromEnv(cfg.DatabaseURL))
		if err != nil {
			log.Fatalf("open tour database: %v", err)
		}
		defer db.Close()
		repo := tourdb.NewPostgresTourJobRepository(db, events.NewPostgresOutbox(db))
		api = composition.ComposeTourAPISlices(repo)
		qualityWorker := workers.New(events.NewPostgresTypedOutbox(db, []string{events.VideoQualityCheckRequestedV1}), repo, quality.BasicVideoChecker{})
		go qualityWorker.Run(ctx)
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux, api)
	}); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux, api *tourapi.API) {
	mux.HandleFunc("GET /v1/tours/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "tour-service", "status": "ok"})
	})
	if api != nil {
		api.RegisterRoutes(mux)
	}
}
