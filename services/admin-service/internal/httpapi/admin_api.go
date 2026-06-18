package httpapi

import "net/http"

type API struct {
	repo AdminRepository
}

func New(repo AdminRepository) *API {
	return &API{repo: repo}
}

func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/admin/listings", api.handleListListings)
	mux.HandleFunc("GET /v1/admin/listings/{id}", api.handleGetListing)
	mux.HandleFunc("POST /v1/admin/listings/{id}/approve", api.handleApproveListing)
	mux.HandleFunc("POST /v1/admin/listings/{id}/reject", api.handleRejectListing)
	mux.HandleFunc("GET /v1/admin/verification", api.handleListVerification)
	mux.HandleFunc("POST /v1/admin/verification/{id}/approve", api.handleApproveVerification)
	mux.HandleFunc("POST /v1/admin/verification/{id}/reject", api.handleRejectVerification)
	mux.HandleFunc("GET /v1/admin/tour-jobs", api.handleListTourJobs)
	mux.HandleFunc("GET /v1/admin/tour-jobs/{id}", api.handleGetTourJob)
	mux.HandleFunc("POST /v1/admin/tour-jobs/{id}/retry", api.handleRetryTourJob)
	mux.HandleFunc("POST /v1/admin/tour-jobs/{id}/cancel", api.handleCancelTourJob)
	mux.HandleFunc("GET /v1/admin/payments", api.handleListPayments)
	mux.HandleFunc("POST /v1/admin/payments/{id}/refund", api.handleRefundPayment)
	mux.HandleFunc("POST /v1/admin/payments/{id}/credit-owner", api.handleCreditOwner)
	mux.HandleFunc("GET /v1/admin/users", api.handleListUsers)
	mux.HandleFunc("POST /v1/admin/users/{id}/suspend", api.handleSuspendUser)
	mux.HandleFunc("POST /v1/admin/users/{id}/activate", api.handleActivateUser)
	mux.HandleFunc("GET /v1/admin/audit-logs", api.handleListAuditLogs)
}
