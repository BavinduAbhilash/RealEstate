package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	mediaapi "github.com/cryptogate/realestate/services/media-service/internal/api"
	"github.com/cryptogate/realestate/services/media-service/internal/composition"
	mediadb "github.com/cryptogate/realestate/services/media-service/internal/db/queries/media"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("media-service", 8083, "MEDIA_DATABASE_URL")
	var api *mediaapi.API
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.ConfigFromEnv(cfg.DatabaseURL))
		if err != nil {
			log.Fatalf("open media database: %v", err)
		}
		defer db.Close()
		api = composition.ComposeMediaAPISlices(mediadb.NewPostgresMediaRepository(db, events.NewPostgresOutbox(db)))
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux, api)
	}); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux, api *mediaapi.API) {
	mux.HandleFunc("GET /v1/media/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "media-service", "status": "ok"})
	})
	if api != nil {
		api.RegisterRoutes(mux)
	}
}
