package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	listingapi "github.com/cryptogate/realestate/services/listing-service/internal/api"
	"github.com/cryptogate/realestate/services/listing-service/internal/composition"
	listingdb "github.com/cryptogate/realestate/services/listing-service/internal/db/queries/listings"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("listing-service", 8082, "LISTING_DATABASE_URL")
	var api *listingapi.API
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.ConfigFromEnv(cfg.DatabaseURL))
		if err != nil {
			log.Fatalf("open listing database: %v", err)
		}
		defer db.Close()
		api = composition.ComposeListingAPISlices(listingdb.NewPostgresListingRepository(db, events.NewPostgresOutbox(db)))
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux, api)
	}); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux, api *listingapi.API) {
	mux.HandleFunc("GET /v1/listings/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "listing-service", "status": "ok"})
	})
	if api != nil {
		api.RegisterRoutes(mux)
	}
}
