package routes

import (
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/admin_console/handlers"
	p "github.com/cryptogate/realestate/services/api-gateway/internal/api/routepolicy"
	"net/http"
)

func Catalog(h *handlers.AdminConsoleHandlers) []p.Route {
	return []p.Route{route("admin.listings.list", http.MethodGet, "/v1/admin/listings", "admin-service", h.Listings), route("admin.listings.detail", http.MethodGet, "/v1/admin/listings/{id}", "admin-service", h.Listing), route("admin.listings.approve", http.MethodPost, "/v1/admin/listings/{id}/approve", "admin-service", h.ApproveListing), route("admin.listings.reject", http.MethodPost, "/v1/admin/listings/{id}/reject", "admin-service", h.RejectListing), route("admin.verification.list", http.MethodGet, "/v1/admin/verification", "admin-service", h.Verification), route("admin.verification.approve", http.MethodPost, "/v1/admin/verification/{id}/approve", "admin-service", h.ApproveVerification), route("admin.verification.reject", http.MethodPost, "/v1/admin/verification/{id}/reject", "admin-service", h.RejectVerification), route("admin.tour-jobs.list", http.MethodGet, "/v1/admin/tour-jobs", "admin-service", h.TourJobs), route("admin.tour-jobs.detail", http.MethodGet, "/v1/admin/tour-jobs/{id}", "admin-service", h.TourJob), route("admin.tour-jobs.retry", http.MethodPost, "/v1/admin/tour-jobs/{id}/retry", "admin-service", h.RetryTourJob), route("admin.tour-jobs.cancel", http.MethodPost, "/v1/admin/tour-jobs/{id}/cancel", "admin-service", h.CancelTourJob), route("admin.payments.list", http.MethodGet, "/v1/admin/payments", "admin-service", h.Payments), route("admin.payments.refund", http.MethodPost, "/v1/admin/payments/{id}/refund", "admin-service", h.Refund), route("admin.payments.credit-owner", http.MethodPost, "/v1/admin/payments/{id}/credit-owner", "admin-service", h.Credit), route("admin.analytics.overview", http.MethodGet, "/v1/admin/analytics/overview", "analytics-service", h.Analytics), route("admin.audit-logs.list", http.MethodGet, "/v1/admin/audit-logs", "admin-service", h.Audit), route("admin.users.list", http.MethodGet, "/v1/admin/users", "user-service", h.Users)}
}
func route(name, method, path, owner string, h http.HandlerFunc) p.Route {
	traffic := p.TrafficAdminRead
	if method != http.MethodGet {
		traffic = p.TrafficAdminWrite
	}
	r := p.New(name, method, path, owner, p.AuthAdmin, traffic, h)
	if method != http.MethodGet {
		r.IdempotencyRequired = true
	}
	return r
}
