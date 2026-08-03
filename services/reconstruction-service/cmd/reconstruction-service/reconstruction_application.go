package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	reconstructionapi "github.com/cryptogate/realestate/services/reconstruction-service/internal/api"
	"github.com/cryptogate/realestate/services/reconstruction-service/internal/artifact"
	reconstructiondb "github.com/cryptogate/realestate/services/reconstruction-service/internal/db/queries/reconstruction"
	"github.com/cryptogate/realestate/services/reconstruction-service/internal/logic/workers"
	"github.com/cryptogate/realestate/services/reconstruction-service/internal/provider"
	kiriprovider "github.com/cryptogate/realestate/services/reconstruction-service/internal/provider/kiri"
	mockprovider "github.com/cryptogate/realestate/services/reconstruction-service/internal/provider/mock"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("reconstruction-service", 8085, "RECONSTRUCTION_DATABASE_URL")
	reconstructionProvider := providerFromEnv()
	var api *reconstructionapi.API
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.ConfigFromEnv(cfg.DatabaseURL))
		if err != nil {
			log.Fatalf("open reconstruction database: %v", err)
		}
		defer db.Close()
		repository := reconstructiondb.NewPostgresReconstructionRepository(db, events.NewPostgresOutbox(db), reconstructionProvider)
		if _, usesKIRI := reconstructionProvider.(kiriprovider.Provider); usesKIRI {
			repository.UseArtifactIngestor(artifact.Ingestor{RootDir: os.Getenv("RECONSTRUCTION_ARTIFACT_DIR")})
		}
		reconstructionWorker := workers.New(
			events.NewPostgresTypedOutbox(db, []string{events.PaymentSucceededV1}),
			repository,
		)
		go reconstructionWorker.Run(ctx)
		go workers.NewProviderPollWorker(repository, 20*time.Second, 10).Run(ctx)
		api = reconstructionapi.New(repository, repository, reconstructionProvider, os.Getenv("RECONSTRUCTION_INTERNAL_TOKEN"))
	} else {
		// Live provider status remains available in local/diagnostic mode even
		// when the database is not configured.
		api = reconstructionapi.New(nil, nil, reconstructionProvider, os.Getenv("RECONSTRUCTION_INTERNAL_TOKEN"))
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) { registerRoutes(mux, api) }); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux, api *reconstructionapi.API) {
	mux.HandleFunc("GET /v1/reconstruction/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "reconstruction-service", "status": "ok"})
	})
	if api != nil {
		api.RegisterRoutes(mux)
	}
}

func providerFromEnv() provider.ReconstructionProvider {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("RECONSTRUCTION_PROVIDER"))) {
	case "kiri":
		return kiriprovider.New(os.Getenv("KIRI_API_KEY"), os.Getenv("KIRI_BASE_URL"), nil)
	case "", "mock":
		return mockprovider.Provider{}
	default:
		log.Printf("unknown RECONSTRUCTION_PROVIDER; using mock provider")
		return mockprovider.Provider{}
	}
}
