package routes

import (
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_payments_tours/handlers"
	p "github.com/cryptogate/realestate/services/api-gateway/internal/api/routepolicy"
	"net/http"
)

func Catalog(h *handlers.OwnerPaymentsToursHandlers) []p.Route {
	return []p.Route{route("owner.payments.orders.create", http.MethodPost, "/v1/owner/payments/orders", "payment-service", p.TrafficPayment, h.CreateOrder), route("owner.payments.orders.detail", http.MethodGet, "/v1/owner/payments/orders/{id}", "payment-service", p.TrafficPayment, h.GetOrder), route("owner.payments.orders.checkout", http.MethodPost, "/v1/owner/payments/orders/{id}/checkout", "payment-service", p.TrafficPayment, h.Checkout), route("owner.payments.orders.status", http.MethodGet, "/v1/owner/payments/orders/{id}/status", "payment-service", p.TrafficPayment, h.OrderStatus), route("owner.invoices.list", http.MethodGet, "/v1/owner/invoices", "billing-service", p.TrafficOwnerRead, h.Invoices), route("owner.tour-jobs.create", http.MethodPost, "/v1/owner/listings/{id}/tour-jobs", "tour-service", p.TrafficCompute, h.CreateJob), route("owner.tour-jobs.detail", http.MethodGet, "/v1/owner/tour-jobs/{id}", "tour-service", p.TrafficOwnerRead, h.GetJob), route("owner.tour-jobs.cancel", http.MethodPost, "/v1/owner/tour-jobs/{id}/cancel", "tour-service", p.TrafficCompute, h.CancelJob), route("owner.tours.publish", http.MethodPost, "/v1/owner/tours/{id}/publish", "tour-service", p.TrafficOwnerWrite, h.PublishTour), route("owner.tours.nodes.list", http.MethodGet, "/v1/owner/tours/{id}/nodes", "walking-point-service", p.TrafficOwnerRead, h.ListNodes), route("owner.tours.nodes.create", http.MethodPost, "/v1/owner/tours/{id}/nodes", "walking-point-service", p.TrafficOwnerWrite, h.CreateNode), route("owner.tours.nodes.update", http.MethodPatch, "/v1/owner/tours/{id}/nodes/{nodeId}", "walking-point-service", p.TrafficOwnerWrite, h.PatchNode), route("owner.tours.nodes.delete", http.MethodDelete, "/v1/owner/tours/{id}/nodes/{nodeId}", "walking-point-service", p.TrafficOwnerWrite, h.DeleteNode), route("owner.tours.edges.create", http.MethodPost, "/v1/owner/tours/{id}/edges", "walking-point-service", p.TrafficOwnerWrite, h.CreateEdge), route("owner.tours.edges.delete", http.MethodDelete, "/v1/owner/tours/{id}/edges/{edgeId}", "walking-point-service", p.TrafficOwnerWrite, h.DeleteEdge)}
}
func route(name, method, path, owner string, traffic p.TrafficClass, h http.HandlerFunc) p.Route {
	r := p.New(name, method, path, owner, p.AuthOwner, traffic, h)
	if method != http.MethodGet {
		r.IdempotencyRequired = true
	}
	return r
}
