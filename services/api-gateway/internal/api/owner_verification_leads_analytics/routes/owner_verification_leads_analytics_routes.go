package routes

import (
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_verification_leads_analytics/handlers"
	p "github.com/cryptogate/realestate/services/api-gateway/internal/api/routepolicy"
	"net/http"
)

func Catalog(h *handlers.OwnerVerificationLeadsAnalyticsHandlers) []p.Route {
	return []p.Route{route("owner.verification.identity", http.MethodPost, "/v1/owner/verification/identity", "verification-service", h.SubmitIdentity), route("owner.verification.status", http.MethodGet, "/v1/owner/verification/status", "verification-service", h.Status), route("owner.documents.create", http.MethodPost, "/v1/owner/listings/{id}/documents", "document-service", h.SubmitDocument), route("owner.documents.list", http.MethodGet, "/v1/owner/listings/{id}/documents", "document-service", h.Documents), route("owner.leads.list", http.MethodGet, "/v1/owner/leads", "lead-service", h.Leads), route("owner.leads.detail", http.MethodGet, "/v1/owner/leads/{id}", "lead-service", h.Lead), route("owner.leads.status", http.MethodPatch, "/v1/owner/leads/{id}/status", "lead-service", h.PatchLead), route("owner.listings.analytics", http.MethodGet, "/v1/owner/listings/{id}/analytics", "analytics-service", h.Analytics)}
}
func route(name, method, path, owner string, h http.HandlerFunc) p.Route {
	traffic := p.TrafficOwnerRead
	if method != http.MethodGet {
		traffic = p.TrafficOwnerWrite
	}
	r := p.New(name, method, path, owner, p.AuthOwner, traffic, h)
	if method != http.MethodGet {
		r.IdempotencyRequired = true
	}
	return r
}
