package routes

import (
	"net/http"
	"time"

	gatewayauth "github.com/cryptogate/realestate/services/api-gateway/internal/auth"
)

type API struct {
	store         *Store
	verifier      gatewayauth.Verifier
	publicLimiter *rateLimiter
}

func NewAPI(verifier gatewayauth.Verifier) *API {
	if verifier == nil {
		verifier = gatewayauth.MockVerifier{}
	}
	return &API{store: NewStore(), verifier: verifier, publicLimiter: newRateLimiter(60, 1*time.Minute)}
}

func Register(mux *http.ServeMux, verifier gatewayauth.Verifier) *API {
	api := NewAPI(verifier)
	api.RegisterRoutes(mux)
	return api
}

func RegisterPublic(mux *http.ServeMux) {
	Register(mux, gatewayauth.MockVerifier{})
}

func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", api.handleHealth)
	mux.HandleFunc("GET /v1/health", api.handleHealth)
	mux.Handle("GET /v1/me", api.requireAny(http.HandlerFunc(api.handleMe)))

	mux.HandleFunc("GET /v1/public/listings", api.handlePublicListings)
	mux.HandleFunc("GET /v1/public/search/listings", api.handlePublicListings)
	mux.HandleFunc("GET /v1/public/listings/{slug}", api.handlePublicListingBySlug)
	mux.HandleFunc("GET /v1/public/listings/{id}/trust-score", api.handlePublicTrustScore)
	mux.HandleFunc("GET /v1/public/tours/{slug}", api.handlePublicTour)
	mux.HandleFunc("GET /v1/public/tours/{slug}/manifest", api.handlePublicTourManifest)
	mux.Handle("POST /v1/public/listings/{id}/leads", api.rateLimitPublic(http.HandlerFunc(api.handleCreatePublicLead)))
	mux.Handle("POST /v1/public/analytics/events", api.rateLimitPublic(http.HandlerFunc(api.handleCreatePublicAnalyticsEvent)))
	mux.HandleFunc("POST /v1/webhooks/mock-payment", api.handleMockPaymentWebhook)

	mux.Handle("POST /v1/owner/listings", api.requireOwner(http.HandlerFunc(api.handleOwnerCreateListing)))
	mux.Handle("GET /v1/owner/listings", api.requireOwner(http.HandlerFunc(api.handleOwnerListListings)))
	mux.Handle("GET /v1/owner/listings/{id}", api.requireOwner(http.HandlerFunc(api.handleOwnerGetListing)))
	mux.Handle("PATCH /v1/owner/listings/{id}", api.requireOwner(http.HandlerFunc(api.handleOwnerUpdateListing)))
	mux.Handle("POST /v1/owner/listings/{id}/submit-review", api.requireOwner(http.HandlerFunc(api.handleOwnerSubmitListingReview)))
	mux.Handle("POST /v1/owner/listings/{id}/publish", api.requireOwner(http.HandlerFunc(api.handleOwnerPublishListing)))
	mux.Handle("POST /v1/owner/listings/{id}/unpublish", api.requireOwner(http.HandlerFunc(api.handleOwnerUnpublishListing)))
	mux.Handle("POST /v1/owner/media/upload-sessions", api.requireOwner(http.HandlerFunc(api.handleOwnerCreateUploadSession)))
	mux.Handle("POST /v1/owner/media/assets", api.requireOwner(http.HandlerFunc(api.handleOwnerCreateMediaAsset)))
	mux.Handle("POST /v1/owner/listings/{id}/media", api.requireOwner(http.HandlerFunc(api.handleOwnerCreateListingMedia)))
	mux.Handle("GET /v1/owner/media/assets/{id}", api.requireOwner(http.HandlerFunc(api.handleOwnerGetMediaAsset)))
	mux.Handle("POST /v1/owner/verification/identity", api.requireOwner(http.HandlerFunc(api.handleOwnerSubmitIdentityVerification)))
	mux.Handle("GET /v1/owner/verification/status", api.requireOwner(http.HandlerFunc(api.handleOwnerVerificationStatus)))
	mux.Handle("POST /v1/owner/listings/{id}/documents", api.requireOwner(http.HandlerFunc(api.handleOwnerSubmitPropertyDocument)))
	mux.Handle("GET /v1/owner/listings/{id}/documents", api.requireOwner(http.HandlerFunc(api.handleOwnerListPropertyDocuments)))
	mux.Handle("POST /v1/owner/payments/orders", api.requireOwner(http.HandlerFunc(api.handleOwnerCreatePaymentOrder)))
	mux.Handle("GET /v1/owner/payments/orders/{id}", api.requireOwner(http.HandlerFunc(api.handleOwnerGetPaymentOrder)))
	mux.Handle("POST /v1/owner/payments/orders/{id}/checkout", api.requireOwner(http.HandlerFunc(api.handleOwnerCheckoutPaymentOrder)))
	mux.Handle("GET /v1/owner/payments/orders/{id}/status", api.requireOwner(http.HandlerFunc(api.handleOwnerPaymentOrderStatus)))
	mux.Handle("GET /v1/owner/invoices", api.requireOwner(http.HandlerFunc(api.handleOwnerInvoices)))
	mux.Handle("POST /v1/owner/listings/{id}/tour-jobs", api.requireOwner(http.HandlerFunc(api.handleOwnerCreateTourJob)))
	mux.Handle("GET /v1/owner/tour-jobs/{id}", api.requireOwner(http.HandlerFunc(api.handleOwnerGetTourJob)))
	mux.Handle("POST /v1/owner/tour-jobs/{id}/cancel", api.requireOwner(http.HandlerFunc(api.handleOwnerCancelTourJob)))
	mux.Handle("POST /v1/owner/tours/{id}/publish", api.requireOwner(http.HandlerFunc(api.handleOwnerPublishTour)))
	mux.Handle("GET /v1/owner/tours/{id}/nodes", api.requireOwner(http.HandlerFunc(api.handleOwnerListTourNodes)))
	mux.Handle("POST /v1/owner/tours/{id}/nodes", api.requireOwner(http.HandlerFunc(api.handleOwnerCreateTourNode)))
	mux.Handle("PATCH /v1/owner/tours/{id}/nodes/{nodeId}", api.requireOwner(http.HandlerFunc(api.handleOwnerPatchTourNode)))
	mux.Handle("DELETE /v1/owner/tours/{id}/nodes/{nodeId}", api.requireOwner(http.HandlerFunc(api.handleOwnerDeleteTourNode)))
	mux.Handle("POST /v1/owner/tours/{id}/edges", api.requireOwner(http.HandlerFunc(api.handleOwnerCreateTourEdge)))
	mux.Handle("DELETE /v1/owner/tours/{id}/edges/{edgeId}", api.requireOwner(http.HandlerFunc(api.handleOwnerDeleteTourEdge)))
	mux.Handle("GET /v1/owner/leads", api.requireOwner(http.HandlerFunc(api.handleOwnerListLeads)))
	mux.Handle("GET /v1/owner/leads/{id}", api.requireOwner(http.HandlerFunc(api.handleOwnerGetLead)))
	mux.Handle("PATCH /v1/owner/leads/{id}/status", api.requireOwner(http.HandlerFunc(api.handleOwnerPatchLeadStatus)))
	mux.Handle("GET /v1/owner/listings/{id}/analytics", api.requireOwner(http.HandlerFunc(api.handleOwnerListingAnalytics)))

	mux.Handle("GET /v1/admin/listings", api.requireAdmin(http.HandlerFunc(api.handleAdminListListings)))
	mux.Handle("GET /v1/admin/listings/{id}", api.requireAdmin(http.HandlerFunc(api.handleAdminGetListing)))
	mux.Handle("POST /v1/admin/listings/{id}/approve", api.requireAdmin(http.HandlerFunc(api.handleAdminApproveListing)))
	mux.Handle("POST /v1/admin/listings/{id}/reject", api.requireAdmin(http.HandlerFunc(api.handleAdminRejectListing)))
	mux.Handle("GET /v1/admin/verification", api.requireAdmin(http.HandlerFunc(api.handleAdminListVerification)))
	mux.Handle("POST /v1/admin/verification/{id}/approve", api.requireAdmin(http.HandlerFunc(api.handleAdminApproveVerification)))
	mux.Handle("POST /v1/admin/verification/{id}/reject", api.requireAdmin(http.HandlerFunc(api.handleAdminRejectVerification)))
	mux.Handle("GET /v1/admin/tour-jobs", api.requireAdmin(http.HandlerFunc(api.handleAdminListTourJobs)))
	mux.Handle("GET /v1/admin/tour-jobs/{id}", api.requireAdmin(http.HandlerFunc(api.handleAdminGetTourJob)))
	mux.Handle("POST /v1/admin/tour-jobs/{id}/retry", api.requireAdmin(http.HandlerFunc(api.handleAdminRetryTourJob)))
	mux.Handle("POST /v1/admin/tour-jobs/{id}/cancel", api.requireAdmin(http.HandlerFunc(api.handleAdminCancelTourJob)))
	mux.Handle("GET /v1/admin/payments", api.requireAdmin(http.HandlerFunc(api.handleAdminListPayments)))
	mux.Handle("POST /v1/admin/payments/{id}/refund", api.requireAdmin(http.HandlerFunc(api.handleAdminRefundPayment)))
	mux.Handle("POST /v1/admin/payments/{id}/credit-owner", api.requireAdmin(http.HandlerFunc(api.handleAdminCreditOwner)))
	mux.Handle("GET /v1/admin/analytics/overview", api.requireAdmin(http.HandlerFunc(api.handleAdminAnalyticsOverview)))
	mux.Handle("GET /v1/admin/audit-logs", api.requireAdmin(http.HandlerFunc(api.handleAdminAuditLogs)))
	mux.Handle("GET /v1/admin/users", api.requireAdmin(http.HandlerFunc(api.handleAdminListUsers)))
}
