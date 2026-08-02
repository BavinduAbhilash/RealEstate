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
	logic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin"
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

func New(store logic.Store) *API {
	s := logic.NewService(store)
	return &API{audit: audith.New(s), listings: listingh.New(s), payments: paymenth.New(s), tours: tourh.New(s), users: userh.New(s), verification: verificationh.New(s)}
}
func (a *API) RegisterRoutes(m *http.ServeMux) {
	listingr.Register(m, a.listings)
	verificationr.Register(m, a.verification)
	tourr.Register(m, a.tours)
	paymentr.Register(m, a.payments)
	userr.Register(m, a.users)
	auditr.Register(m, a.audit)
}
