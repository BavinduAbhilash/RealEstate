package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	mockprovider "github.com/cryptogate/realestate/services/notification-service/internal/provider/mock"
	"github.com/cryptogate/realestate/services/notification-service/internal/repository"
	"github.com/cryptogate/realestate/services/notification-service/internal/worker"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("notification-service", 8092, "NOTIFICATION_DATABASE_URL")
	var notificationWorker *worker.Worker
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.Config{URL: cfg.DatabaseURL})
		if err != nil {
			log.Fatalf("open notification database: %v", err)
		}
		defer db.Close()
		notificationWorker = worker.New(events.NewPostgresTypedOutbox(db, []string{events.NotificationRequestedV1}), repository.NewPostgresNotificationRepository(db), mockprovider.DeliveryProvider{})
		go notificationWorker.Run(ctx)
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux, notificationWorker)
	}); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux, notificationWorker *worker.Worker) {
	mux.HandleFunc("GET /v1/notifications/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "notification-service", "status": "ok"})
	})
	if notificationWorker != nil {
		mux.HandleFunc("POST /v1/notifications/process-once", func(w http.ResponseWriter, r *http.Request) {
			role := r.Header.Get("X-Role")
			if role != "ADMIN" && role != "SUPER_ADMIN" {
				http.Error(w, "admin role required", http.StatusForbidden)
				return
			}
			if err := notificationWorker.ProcessOnce(r.Context()); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			httpservice.WriteJSON(w, http.StatusOK, map[string]string{"status": "processed"})
		})
	}
}
