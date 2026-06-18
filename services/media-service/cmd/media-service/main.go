package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	"github.com/cryptogate/realestate/services/media-service/internal/httpapi"
	"github.com/cryptogate/realestate/services/media-service/internal/repository"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("media-service", 8083, "MEDIA_DATABASE_URL")
	var api *httpapi.API
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.Config{URL: cfg.DatabaseURL})
		if err != nil {
			log.Fatalf("open media database: %v", err)
		}
		defer db.Close()
		api = httpapi.New(repository.NewPostgresMediaRepository(db, events.NewPostgresOutbox(db)))
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux, api)
	}); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux, api *httpapi.API) {
	mux.HandleFunc("GET /v1/media/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "media-service", "status": "ok"})
	})
	if api != nil {
		api.RegisterRoutes(mux)
	}
}
