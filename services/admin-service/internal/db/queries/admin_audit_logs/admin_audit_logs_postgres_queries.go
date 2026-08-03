package admin_audit_logs

import storage "github.com/cryptogate/realestate/services/admin-service/internal/db/queries/admin"

// AdminAuditLogsQueries is the database layer owned by the admin_audit_logs API slice.
type AdminAuditLogsQueries struct {
	*storage.PostgresAdminRepository
}

func NewAdminAuditLogsQueries(repository *storage.PostgresAdminRepository) *AdminAuditLogsQueries {
	return &AdminAuditLogsQueries{PostgresAdminRepository: repository}
}
