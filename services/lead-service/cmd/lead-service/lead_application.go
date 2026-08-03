package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	leadapi "github.com/cryptogate/realestate/services/lead-service/internal/api"
	"github.com/cryptogate/realestate/services/lead-service/internal/composition"
	leaddb "github.com/cryptogate/realestate/services/lead-service/internal/db/queries/leads"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("lead-service", 8089, "LEAD_DATABASE_URL")
	var api *leadapi.API
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.ConfigFromEnv(cfg.DatabaseURL))
		if err != nil {
			log.Fatalf("open lead database: %v", err)
		}
		defer db.Close()
		api = composition.ComposeLeadAPISlices(leaddb.NewPostgresLeadRepository(db, events.NewPostgresOutbox(db)))
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux, api)
	}); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux, api *leadapi.API) {
	mux.HandleFunc("GET /v1/leads/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "lead-service", "status": "ok"})
	})
	if api != nil {
		api.RegisterRoutes(mux)
	}
}
