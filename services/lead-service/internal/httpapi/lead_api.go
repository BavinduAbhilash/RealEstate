package httpapi

import "net/http"

type API struct {
	repo LeadRepository
}

func New(repo LeadRepository) *API {
	return &API{repo: repo}
}

func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/public/listings/{id}/leads", api.handleCreateAnonymousLead)
	mux.HandleFunc("GET /v1/owner/leads", api.handleOwnerListLeads)
	mux.HandleFunc("GET /v1/owner/leads/{id}", api.handleOwnerGetLead)
	mux.HandleFunc("PATCH /v1/owner/leads/{id}/status", api.handleOwnerUpdateLeadStatus)
}
