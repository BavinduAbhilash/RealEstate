package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	analyticsapi "github.com/cryptogate/realestate/services/analytics-service/internal/api"
	"github.com/cryptogate/realestate/services/analytics-service/internal/composition"
	analyticsdb "github.com/cryptogate/realestate/services/analytics-service/internal/db/queries/analytics"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("analytics-service", 8094, "ANALYTICS_DATABASE_URL")
	var api *analyticsapi.API
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.ConfigFromEnv(cfg.DatabaseURL))
		if err != nil {
			log.Fatalf("open analytics database: %v", err)
		}
		defer db.Close()
		api = composition.ComposeAnalyticsAPISlices(analyticsdb.NewPostgresAnalyticsRepository(db, events.NewPostgresOutbox(db)))
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux, api)
	}); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux, api *analyticsapi.API) {
	mux.HandleFunc("GET /v1/analytics/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "analytics-service", "status": "ok"})
	})
	if api != nil {
		api.RegisterRoutes(mux)
	}
}
