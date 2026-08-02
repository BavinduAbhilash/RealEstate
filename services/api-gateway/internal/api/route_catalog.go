package api

import (
	"time"

	adminhandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/admin_console/handlers"
	adminroutes "github.com/cryptogate/realestate/services/api-gateway/internal/api/admin_console/routes"
	listinghandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_listings_media/handlers"
	listingroutes "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_listings_media/routes"
	paymenthandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_payments_tours/handlers"
	paymentroutes "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_payments_tours/routes"
	verificationhandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_verification_leads_analytics/handlers"
	verificationroutes "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_verification_leads_analytics/routes"
	webhookhandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/payment_webhooks/handlers"
	webhookroutes "github.com/cryptogate/realestate/services/api-gateway/internal/api/payment_webhooks/routes"
	publichandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/public_visitors/handlers"
	publicroutes "github.com/cryptogate/realestate/services/api-gateway/internal/api/public_visitors/routes"
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/routepolicy"
	systemhandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/system/handlers"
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
	items = append(items, systemroutes.Catalog(systemhandlers.New(api))...)
	items = append(items, publicroutes.Catalog(publichandlers.New(api))...)
	items = append(items, webhookroutes.Catalog(webhookhandlers.New(api))...)
	items = append(items, listingroutes.Catalog(listinghandlers.New(api))...)
	items = append(items, paymentroutes.Catalog(paymenthandlers.New(api))...)
	items = append(items, verificationroutes.Catalog(verificationhandlers.New(api))...)
	items = append(items, adminroutes.Catalog(adminhandlers.New(api))...)
	return items
}
