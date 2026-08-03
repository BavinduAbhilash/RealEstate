package api

import (
	"time"

	adminroutes "github.com/cryptogate/realestate/services/api-gateway/internal/api/admin_console/routes"
	listingroutes "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_listings_media/routes"
	paymentroutes "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_payments_tours/routes"
	verificationroutes "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_verification_leads_analytics/routes"
	webhookroutes "github.com/cryptogate/realestate/services/api-gateway/internal/api/payment_webhooks/routes"
	publicroutes "github.com/cryptogate/realestate/services/api-gateway/internal/api/public_visitors/routes"
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/routepolicy"
	systemroutes "github.com/cryptogate/realestate/services/api-gateway/internal/api/system/routes"
)

type AuthMode = routepolicy.AuthMode

const (
	AuthPublic = routepolicy.AuthPublic
	AuthAny    = routepolicy.AuthAny
	AuthOwner  = routepolicy.AuthOwner
	AuthAdmin  = routepolicy.AuthAdmin
)

type TrafficClass = routepolicy.TrafficClass

const (
	TrafficUnmetered   = routepolicy.TrafficUnmetered
	TrafficHealth      = routepolicy.TrafficHealth
	TrafficPublicRead  = routepolicy.TrafficPublicRead
	TrafficPublicWrite = routepolicy.TrafficPublicWrite
	TrafficOwnerRead   = routepolicy.TrafficOwnerRead
	TrafficOwnerWrite  = routepolicy.TrafficOwnerWrite
	TrafficCompute     = routepolicy.TrafficCompute
	TrafficPayment     = routepolicy.TrafficPayment
	TrafficWebhook     = routepolicy.TrafficWebhook
	TrafficAdminRead   = routepolicy.TrafficAdminRead
	TrafficAdminWrite  = routepolicy.TrafficAdminWrite
)

type Route = routepolicy.Route

type RouteDescriptor struct {
	Name                string        `json:"name"`
	Method              string        `json:"method"`
	Path                string        `json:"path"`
	OwnerService        string        `json:"owner_service"`
	Auth                AuthMode      `json:"auth"`
	TrafficClass        TrafficClass  `json:"traffic_class"`
	Timeout             time.Duration `json:"timeout"`
	MaxBodyBytes        int64         `json:"max_body_bytes"`
	CacheControl        string        `json:"cache_control,omitempty"`
	IdempotencyRequired bool          `json:"idempotency_required"`
}

func (api *API) RouteDescriptors() []RouteDescriptor {
	items := api.routeCatalog()
	out := make([]RouteDescriptor, 0, len(items))
	for _, r := range items {
		out = append(out, RouteDescriptor{Name: r.Name, Method: r.Method, Path: r.Path, OwnerService: r.OwnerService, Auth: r.Auth, TrafficClass: r.TrafficClass, Timeout: r.Timeout, MaxBodyBytes: r.MaxBodyBytes, CacheControl: r.CacheControl, IdempotencyRequired: r.IdempotencyRequired})
	}
	return out
}

func (api *API) routeCatalog() []Route {
	items := make([]Route, 0, 64)
	items = append(items, systemroutes.Catalog(api.slices.System)...)
	items = append(items, publicroutes.Catalog(api.slices.PublicVisitors)...)
	items = append(items, webhookroutes.Catalog(api.slices.PaymentWebhooks)...)
	items = append(items, listingroutes.Catalog(api.slices.OwnerListingsMedia)...)
	items = append(items, paymentroutes.Catalog(api.slices.OwnerPaymentsTours)...)
	items = append(items, verificationroutes.Catalog(api.slices.OwnerVerificationLeadsAnalytics)...)
	items = append(items, adminroutes.Catalog(api.slices.AdminConsole)...)
	return items
}
