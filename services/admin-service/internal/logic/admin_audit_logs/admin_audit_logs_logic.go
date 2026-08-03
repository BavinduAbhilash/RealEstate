package admin_audit_logs

import domain "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin"

// AdminAuditLogsLogic is the independently composable logic layer for the admin_audit_logs API.
type AdminAuditLogsLogic struct {
	*domain.AdminUseCases
}

func NewAdminAuditLogsLogic(store domain.Store) *AdminAuditLogsLogic {
	return &AdminAuditLogsLogic{AdminUseCases: domain.NewAdminUseCases(store)}
}
