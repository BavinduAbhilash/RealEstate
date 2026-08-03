package process_notifications

import storage "github.com/cryptogate/realestate/services/notification-service/internal/db/queries/notifications"

// ProcessNotificationsQueries is the database layer owned by the process_notifications API slice.
type ProcessNotificationsQueries struct {
	*storage.PostgresNotificationRepository
}

func NewProcessNotificationsQueries(repository *storage.PostgresNotificationRepository) *ProcessNotificationsQueries {
	return &ProcessNotificationsQueries{PostgresNotificationRepository: repository}
}
