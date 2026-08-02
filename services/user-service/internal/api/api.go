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
	logic "github.com/cryptogate/realestate/services/user-service/internal/logic/users"
	"net/http"
)

type API struct {
	admin *adminh.Handler
	auth  *authh.Handler
	buyer *buyerh.Handler
	owner *ownerh.Handler
}

func New(store logic.Store) *API {
	service := logic.NewService(store)
	return &API{admin: adminh.New(service), auth: authh.New(service), buyer: buyerh.New(service), owner: ownerh.New(service)}
}
func (a *API) RegisterRoutes(mux *http.ServeMux) {
	authr.Register(mux, a.auth)
	ownerr.Register(mux, a.owner)
	buyerr.Register(mux, a.buyer)
	adminr.Register(mux, a.admin)
}
