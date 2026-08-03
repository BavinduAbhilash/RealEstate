package api

import (
	audith "github.com/cryptogate/realestate/services/admin-service/internal/api/admin_audit_logs/handlers"
	auditr "github.com/cryptogate/realestate/services/admin-service/internal/api/admin_audit_logs/routes"
	listingh "github.com/cryptogate/realestate/services/admin-service/internal/api/admin_listings/handlers"
	listingr "github.com/cryptogate/realestate/services/admin-service/internal/api/admin_listings/routes"
	paymenth "github.com/cryptogate/realestate/services/admin-service/internal/api/admin_payments/handlers"
	paymentr "github.com/cryptogate/realestate/services/admin-service/internal/api/admin_payments/routes"
	tourh "github.com/cryptogate/realestate/services/admin-service/internal/api/admin_tour_jobs/handlers"
	tourr "github.com/cryptogate/realestate/services/admin-service/internal/api/admin_tour_jobs/routes"
	userh "github.com/cryptogate/realestate/services/admin-service/internal/api/admin_users/handlers"
	userr "github.com/cryptogate/realestate/services/admin-service/internal/api/admin_users/routes"
	verificationh "github.com/cryptogate/realestate/services/admin-service/internal/api/admin_verification/handlers"
	verificationr "github.com/cryptogate/realestate/services/admin-service/internal/api/admin_verification/routes"
	domain "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin"
	auditlogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_audit_logs"
	listinglogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_listings"
	paymentlogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_payments"
	tourlogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_tour_jobs"
	userlogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_users"
	verificationlogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_verification"
	"net/http"
)

type API struct {
	audit        *audith.Handler
	listings     *listingh.Handler
	payments     *paymenth.Handler
	tours        *tourh.Handler
	users        *userh.Handler
	verification *verificationh.Handler
}

func New(audit *auditlogic.AdminAuditLogsLogic, listings *listinglogic.AdminListingsLogic, payments *paymentlogic.AdminPaymentsLogic, tours *tourlogic.AdminTourJobsLogic, users *userlogic.AdminUsersLogic, verification *verificationlogic.AdminVerificationLogic) *API {
	return &API{audit: audith.New(audit), listings: listingh.New(listings), payments: paymenth.New(payments), tours: tourh.New(tours), users: userh.New(users), verification: verificationh.New(verification)}
}
func ComposeAdminAPISlicesFromStore(store domain.Store) *API {
	return New(auditlogic.NewAdminAuditLogsLogic(store), listinglogic.NewAdminListingsLogic(store), paymentlogic.NewAdminPaymentsLogic(store), tourlogic.NewAdminTourJobsLogic(store), userlogic.NewAdminUsersLogic(store), verificationlogic.NewAdminVerificationLogic(store))
}
func (a *API) RegisterRoutes(m *http.ServeMux) {
	listingr.Register(m, a.listings)
	verificationr.Register(m, a.verification)
	tourr.Register(m, a.tours)
	paymentr.Register(m, a.payments)
	userr.Register(m, a.users)
	auditr.Register(m, a.audit)
}
