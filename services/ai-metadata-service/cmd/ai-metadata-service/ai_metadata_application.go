package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	metadatadb "github.com/cryptogate/realestate/services/ai-metadata-service/internal/db/queries/metadata"
	"github.com/cryptogate/realestate/services/ai-metadata-service/internal/logic/workers"
	mockprovider "github.com/cryptogate/realestate/services/ai-metadata-service/internal/provider/mock"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("ai-metadata-service", 8087, "AI_METADATA_DATABASE_URL")
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.ConfigFromEnv(cfg.DatabaseURL))
		if err != nil {
			log.Fatalf("open ai metadata database: %v", err)
		}
		defer db.Close()
		aiWorker := workers.New(
			events.NewPostgresTypedOutbox(db, []string{events.WalkingPointsGeneratedV1}),
			metadatadb.NewPostgresMetadataRepository(db, events.NewPostgresOutbox(db), mockprovider.Provider{}),
		)
		go aiWorker.Run(ctx)
	}
	if err := httpservice.Run(ctx, cfg, registerRoutes); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/ai-metadata/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "ai-metadata-service", "status": "ok"})
	})
}
