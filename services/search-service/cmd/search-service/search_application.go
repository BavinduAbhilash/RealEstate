package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	searchapi "github.com/cryptogate/realestate/services/search-service/internal/api"
	"github.com/cryptogate/realestate/services/search-service/internal/composition"
	postgressearch "github.com/cryptogate/realestate/services/search-service/internal/db/queries/listings"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("search-service", 8088, "SEARCH_DATABASE_URL")
	var api *searchapi.API
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.ConfigFromEnv(cfg.DatabaseURL))
		if err != nil {
			log.Fatalf("open search database: %v", err)
		}
		defer db.Close()
		api = composition.ComposeSearchAPISlices(postgressearch.New(db))
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux, api)
	}); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux, api *searchapi.API) {
	mux.HandleFunc("GET /v1/search/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "search-service", "status": "ok"})
	})
	if api != nil {
		api.RegisterRoutes(mux)
	}
}
