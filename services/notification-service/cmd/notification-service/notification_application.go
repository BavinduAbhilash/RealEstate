package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/database"
	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	notificationapi "github.com/cryptogate/realestate/services/notification-service/internal/api"
	notificationdb "github.com/cryptogate/realestate/services/notification-service/internal/db/queries/notifications"
	processdb "github.com/cryptogate/realestate/services/notification-service/internal/db/queries/process_notifications"
	"github.com/cryptogate/realestate/services/notification-service/internal/logic/notifications"
	processlogic "github.com/cryptogate/realestate/services/notification-service/internal/logic/process_notifications"
	"github.com/cryptogate/realestate/services/notification-service/internal/logic/workers"
	mockprovider "github.com/cryptogate/realestate/services/notification-service/internal/provider/mock"
)

func main() {
	ctx := context.Background()
	cfg := httpservice.ConfigFromEnv("notification-service", 8092, "NOTIFICATION_DATABASE_URL")
	var notificationWorker *workers.Worker
	var app *notificationapi.API
	if cfg.DatabaseURL != "" {
		db, err := database.Open(ctx, database.ConfigFromEnv(cfg.DatabaseURL))
		if err != nil {
			log.Fatalf("open notification database: %v", err)
		}
		defer db.Close()
		notificationStore := notificationdb.NewPostgresNotificationRepository(db)
		processQueries := processdb.NewProcessNotificationsQueries(notificationStore)
		notificationWorker = workers.New(events.NewPostgresTypedOutbox(db, []string{events.NotificationRequestedV1}), notifications.NewNotificationUseCases(processQueries), mockprovider.DeliveryProvider{})
		app = notificationapi.New(processlogic.NewProcessNotificationsLogic(notificationWorker))
		go notificationWorker.Run(ctx)
	}
	if err := httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		registerRoutes(mux, app)
	}); err != nil {
		log.Fatal(err)
	}
}

func registerRoutes(mux *http.ServeMux, app *notificationapi.API) {
	mux.HandleFunc("GET /v1/notifications/health", func(w http.ResponseWriter, r *http.Request) {
		httpservice.WriteJSON(w, http.StatusOK, map[string]string{"service": "notification-service", "status": "ok"})
	})
	if app != nil {
		app.RegisterRoutes(mux)
	}
}
