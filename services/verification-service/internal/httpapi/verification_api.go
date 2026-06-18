package httpapi

import "net/http"

type API struct {
	repo VerificationRepository
}

func New(repo VerificationRepository) *API {
	return &API{repo: repo}
}

func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/verification/identity", api.handleSubmitIdentity)
	mux.HandleFunc("GET /v1/verification/status", api.handleOwnerStatus)
	mux.HandleFunc("POST /v1/listings/{id}/documents", api.handleSubmitPropertyDocument)
	mux.HandleFunc("GET /v1/listings/{id}/documents", api.handleOwnerPropertyDocuments)
	mux.HandleFunc("POST /v1/owner/verification/identity", api.handleSubmitIdentity)
	mux.HandleFunc("GET /v1/owner/verification/status", api.handleOwnerStatus)
	mux.HandleFunc("POST /v1/owner/listings/{id}/documents", api.handleSubmitPropertyDocument)
	mux.HandleFunc("GET /v1/owner/listings/{id}/documents", api.handleOwnerPropertyDocuments)
	mux.HandleFunc("GET /v1/public/listings/{id}/trust-score", api.handlePublicTrustScore)
	mux.HandleFunc("GET /v1/admin/verification", api.handleAdminReviewQueue)
	mux.HandleFunc("POST /v1/admin/verification/{id}/approve", api.handleAdminApprove)
	mux.HandleFunc("POST /v1/admin/verification/{id}/reject", api.handleAdminReject)
}
