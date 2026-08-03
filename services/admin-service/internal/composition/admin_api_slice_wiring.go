package composition

import (
	api "github.com/cryptogate/realestate/services/admin-service/internal/api"
	storage "github.com/cryptogate/realestate/services/admin-service/internal/db/queries/admin"
	adminauditlogsdb "github.com/cryptogate/realestate/services/admin-service/internal/db/queries/admin_audit_logs"
	adminlistingsdb "github.com/cryptogate/realestate/services/admin-service/internal/db/queries/admin_listings"
	adminpaymentsdb "github.com/cryptogate/realestate/services/admin-service/internal/db/queries/admin_payments"
	admintourjobsdb "github.com/cryptogate/realestate/services/admin-service/internal/db/queries/admin_tour_jobs"
	adminusersdb "github.com/cryptogate/realestate/services/admin-service/internal/db/queries/admin_users"
	adminverificationdb "github.com/cryptogate/realestate/services/admin-service/internal/db/queries/admin_verification"
	adminauditlogslogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_audit_logs"
	adminlistingslogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_listings"
	adminpaymentslogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_payments"
	admintourjobslogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_tour_jobs"
	adminuserslogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_users"
	adminverificationlogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_verification"
)

// ComposeAdminAPISlices wires matching API, logic, and database slices without hiding them in a generic service.
func ComposeAdminAPISlices(repository *storage.PostgresAdminRepository) *api.API {
	adminAuditLogsQueries := adminauditlogsdb.NewAdminAuditLogsQueries(repository)
	adminAuditLogsLogic := adminauditlogslogic.NewAdminAuditLogsLogic(adminAuditLogsQueries)
	adminListingsQueries := adminlistingsdb.NewAdminListingsQueries(repository)
	adminListingsLogic := adminlistingslogic.NewAdminListingsLogic(adminListingsQueries)
	adminPaymentsQueries := adminpaymentsdb.NewAdminPaymentsQueries(repository)
	adminPaymentsLogic := adminpaymentslogic.NewAdminPaymentsLogic(adminPaymentsQueries)
	adminTourJobsQueries := admintourjobsdb.NewAdminTourJobsQueries(repository)
	adminTourJobsLogic := admintourjobslogic.NewAdminTourJobsLogic(adminTourJobsQueries)
	adminUsersQueries := adminusersdb.NewAdminUsersQueries(repository)
	adminUsersLogic := adminuserslogic.NewAdminUsersLogic(adminUsersQueries)
	adminVerificationQueries := adminverificationdb.NewAdminVerificationQueries(repository)
	adminVerificationLogic := adminverificationlogic.NewAdminVerificationLogic(adminVerificationQueries)
	return api.New(adminAuditLogsLogic, adminListingsLogic, adminPaymentsLogic, adminTourJobsLogic, adminUsersLogic, adminVerificationLogic)
}
