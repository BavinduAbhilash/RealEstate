package api

import (
	adminh "github.com/cryptogate/realestate/services/user-service/internal/api/admin_users/handlers"
	adminr "github.com/cryptogate/realestate/services/user-service/internal/api/admin_users/routes"
	authh "github.com/cryptogate/realestate/services/user-service/internal/api/auth_users/handlers"
	authr "github.com/cryptogate/realestate/services/user-service/internal/api/auth_users/routes"
	buyerh "github.com/cryptogate/realestate/services/user-service/internal/api/buyer_profiles/handlers"
	buyerr "github.com/cryptogate/realestate/services/user-service/internal/api/buyer_profiles/routes"
	ownerh "github.com/cryptogate/realestate/services/user-service/internal/api/owner_profiles/handlers"
	ownerr "github.com/cryptogate/realestate/services/user-service/internal/api/owner_profiles/routes"
	adminlogic "github.com/cryptogate/realestate/services/user-service/internal/logic/admin_users"
	authlogic "github.com/cryptogate/realestate/services/user-service/internal/logic/auth_users"
	buyerlogic "github.com/cryptogate/realestate/services/user-service/internal/logic/buyer_profiles"
	ownerlogic "github.com/cryptogate/realestate/services/user-service/internal/logic/owner_profiles"
	domain "github.com/cryptogate/realestate/services/user-service/internal/logic/users"
	"net/http"
)

type API struct {
	admin *adminh.Handler
	auth  *authh.Handler
	buyer *buyerh.Handler
	owner *ownerh.Handler
}

func New(admin *adminlogic.AdminUsersLogic, auth *authlogic.AuthUsersLogic, buyer *buyerlogic.BuyerProfilesLogic, owner *ownerlogic.OwnerProfilesLogic) *API {
	return &API{admin: adminh.New(admin), auth: authh.New(auth), buyer: buyerh.New(buyer), owner: ownerh.New(owner)}
}
func ComposeUserAPISlicesFromStore(store domain.Store) *API {
	return New(adminlogic.NewAdminUsersLogic(store), authlogic.NewAuthUsersLogic(store), buyerlogic.NewBuyerProfilesLogic(store), ownerlogic.NewOwnerProfilesLogic(store))
}
func (a *API) RegisterRoutes(mux *http.ServeMux) {
	authr.Register(mux, a.auth)
	ownerr.Register(mux, a.owner)
	buyerr.Register(mux, a.buyer)
	adminr.Register(mux, a.admin)
}
