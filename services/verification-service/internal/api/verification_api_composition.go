package api

import (
	adminh "github.com/cryptogate/realestate/services/verification-service/internal/api/admin_verification/handlers"
	adminr "github.com/cryptogate/realestate/services/verification-service/internal/api/admin_verification/routes"
	ownerh "github.com/cryptogate/realestate/services/verification-service/internal/api/owner_verification/handlers"
	ownerr "github.com/cryptogate/realestate/services/verification-service/internal/api/owner_verification/routes"
	publich "github.com/cryptogate/realestate/services/verification-service/internal/api/public_trust_scores/handlers"
	publicr "github.com/cryptogate/realestate/services/verification-service/internal/api/public_trust_scores/routes"
	adminlogic "github.com/cryptogate/realestate/services/verification-service/internal/logic/admin_verification"
	ownerlogic "github.com/cryptogate/realestate/services/verification-service/internal/logic/owner_verification"
	publiclogic "github.com/cryptogate/realestate/services/verification-service/internal/logic/public_trust_scores"
	domain "github.com/cryptogate/realestate/services/verification-service/internal/logic/verification"
	"net/http"
)

type API struct {
	admin  *adminh.Handler
	owner  *ownerh.Handler
	public *publich.Handler
}

func New(admin *adminlogic.AdminVerificationLogic, owner *ownerlogic.OwnerVerificationLogic, public *publiclogic.PublicTrustScoresLogic) *API {
	return &API{admin: adminh.New(admin), owner: ownerh.New(owner), public: publich.New(public)}
}
func ComposeVerificationAPISlicesFromStore(store domain.Store) *API {
	return New(adminlogic.NewAdminVerificationLogic(store), ownerlogic.NewOwnerVerificationLogic(store), publiclogic.NewPublicTrustScoresLogic(store))
}
func (a *API) RegisterRoutes(m *http.ServeMux) {
	ownerr.Register(m, a.owner)
	publicr.Register(m, a.public)
	adminr.Register(m, a.admin)
}
