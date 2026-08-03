package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	adminapi "github.com/cryptogate/realestate/services/admin-service/internal/api"
	"github.com/cryptogate/realestate/services/admin-service/internal/composition"
	admindb "github.com/cryptogate/realestate/services/admin-service/internal/db/queries/admin"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("admin-service", 8093, "ADMIN_DATABASE_URL")
	var api *adminapi.API
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.ConfigFromEnv(cfg.DatabaseURL))
		if err != nil {
			log.Fatalf("open admin database: %v", err)
		}
		defer db.Close()
		api = composition.ComposeAdminAPISlices(admindb.NewPostgresAdminRepository(db, events.NewPostgresOutbox(db)))
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux, api)
	}); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux, api *adminapi.API) {
	mux.HandleFunc("GET /v1/admin/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "admin-service", "status": "ok"})
	})
	if api != nil {
		api.RegisterRoutes(mux)
	}
}
