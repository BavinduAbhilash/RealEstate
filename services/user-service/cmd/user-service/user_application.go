package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	userapi "github.com/cryptogate/realestate/services/user-service/internal/api"
	"github.com/cryptogate/realestate/services/user-service/internal/composition"
	userdb "github.com/cryptogate/realestate/services/user-service/internal/db/queries/users"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("user-service", 8081, "USER_DATABASE_URL")
	var api *userapi.API
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.ConfigFromEnv(cfg.DatabaseURL))
		if err != nil {
			log.Fatalf("open user database: %v", err)
		}
		defer db.Close()
		api = composition.ComposeUserAPISlices(userdb.NewPostgresUserRepository(db))
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux, api)
	}); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux, api *userapi.API) {
	mux.HandleFunc("GET /v1/users/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "user-service", "status": "ok"})
	})
	if api != nil {
		api.RegisterRoutes(mux)
	}
}
