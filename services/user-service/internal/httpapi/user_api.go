package httpapi

import "net/http"

type API struct {
	repo UserRepository
}

func New(repo UserRepository) *API {
	return &API{repo: repo}
}

func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/me", api.handleMe)
	mux.HandleFunc("POST /v1/auth/users", api.handleUpsertUser)
	mux.HandleFunc("POST /v1/owner/profile", api.handleUpsertOwnerProfile)
	mux.HandleFunc("PATCH /v1/owner/profile", api.handleUpsertOwnerProfile)
	mux.HandleFunc("GET /v1/owner/profile", api.handleGetOwnerProfile)
	mux.HandleFunc("POST /v1/buyer/profile", api.handleUpsertBuyerProfile)
	mux.HandleFunc("GET /v1/buyer/profile", api.handleGetBuyerProfile)
	mux.HandleFunc("POST /v1/admin/users/{id}/roles", api.handleAssignRole)
	mux.HandleFunc("POST /v1/admin/users/{id}/suspend", api.handleSuspendUser)
	mux.HandleFunc("POST /v1/admin/users/{id}/activate", api.handleActivateUser)
}
