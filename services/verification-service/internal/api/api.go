package api

import (
	adminh "github.com/cryptogate/realestate/services/verification-service/internal/api/admin_verification/handlers"
	adminr "github.com/cryptogate/realestate/services/verification-service/internal/api/admin_verification/routes"
	ownerh "github.com/cryptogate/realestate/services/verification-service/internal/api/owner_verification/handlers"
	ownerr "github.com/cryptogate/realestate/services/verification-service/internal/api/owner_verification/routes"
	publich "github.com/cryptogate/realestate/services/verification-service/internal/api/public_trust_scores/handlers"
	publicr "github.com/cryptogate/realestate/services/verification-service/internal/api/public_trust_scores/routes"
	logic "github.com/cryptogate/realestate/services/verification-service/internal/logic/verification"
	"net/http"
)

type API struct {
	admin  *adminh.Handler
	owner  *ownerh.Handler
	public *publich.Handler
}

func New(store logic.Store) *API {
	s := logic.NewService(store)
	return &API{admin: adminh.New(s), owner: ownerh.New(s), public: publich.New(s)}
}
func (a *API) RegisterRoutes(m *http.ServeMux) {
	ownerr.Register(m, a.owner)
	publicr.Register(m, a.public)
	adminr.Register(m, a.admin)
}
