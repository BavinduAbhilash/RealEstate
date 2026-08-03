package api

import (
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	adminhandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/admin_console/handlers"
	listinghandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_listings_media/handlers"
	paymenthandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_payments_tours/handlers"
	verificationhandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_verification_leads_analytics/handlers"
	webhookhandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/payment_webhooks/handlers"
	publichandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/public_visitors/handlers"
	systemhandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/system/handlers"
	gatewayauth "github.com/cryptogate/realestate/services/api-gateway/internal/auth"
	adminlogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/admin_console"
	gatewaylogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"
	listinglogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/owner_listings_media"
	paymentlogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/owner_payments_tours"
	verificationlogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/owner_verification_leads_analytics"
	webhooklogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/payment_webhooks"
	publiclogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/public_visitors"
	systemlogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/system"
)

type GatewayAPISlices struct {
	AdminConsole                    *adminhandlers.AdminConsoleHandlers
	OwnerListingsMedia              *listinghandlers.OwnerListingsMediaHandlers
	OwnerPaymentsTours              *paymenthandlers.OwnerPaymentsToursHandlers
	OwnerVerificationLeadsAnalytics *verificationhandlers.OwnerVerificationLeadsAnalyticsHandlers
	PaymentWebhooks                 *webhookhandlers.PaymentWebhooksHandlers
	PublicVisitors                  *publichandlers.PublicVisitorsHandlers
	System                          *systemhandlers.SystemHandlers
}

type API struct {
	slices            GatewayAPISlices
	gatewayRuntime    *gatewaylogic.GatewayRuntime
	verifier          gatewayauth.Verifier
	limiters          map[TrafficClass]*rateLimiter
	concurrency       map[TrafficClass]*concurrencyLimiter
	trustProxyHeaders bool
	trustedProxyNets  []*net.IPNet
	webhookSecret     []byte
	webhookTolerance  time.Duration
	environment       string
}

func NewAPI(verifier gatewayauth.Verifier) *API {
	runtime := gatewaylogic.NewGatewayRuntime()
	api := NewAPIWithSlices(verifier, GatewayAPISlices{
		AdminConsole:                    adminhandlers.NewAdminConsoleHandlers(adminlogic.NewAdminConsoleLogic(runtime)),
		OwnerListingsMedia:              listinghandlers.NewOwnerListingsMediaHandlers(listinglogic.NewOwnerListingsMediaLogic(runtime)),
		OwnerPaymentsTours:              paymenthandlers.NewOwnerPaymentsToursHandlers(paymentlogic.NewOwnerPaymentsToursLogic(runtime)),
		OwnerVerificationLeadsAnalytics: verificationhandlers.NewOwnerVerificationLeadsAnalyticsHandlers(verificationlogic.NewOwnerVerificationLeadsAnalyticsLogic(runtime)),
		PaymentWebhooks:                 webhookhandlers.NewPaymentWebhooksHandlers(webhooklogic.NewPaymentWebhooksLogic(runtime)),
		PublicVisitors:                  publichandlers.NewPublicVisitorsHandlers(publiclogic.NewPublicVisitorsLogic(runtime)),
		System:                          systemhandlers.NewSystemHandlers(systemlogic.NewSystemLogic(runtime)),
	})
	api.gatewayRuntime = runtime
	return api
}

func NewAPIWithSlices(verifier gatewayauth.Verifier, slices GatewayAPISlices) *API {
	if verifier == nil {
		verifier = gatewayauth.MockVerifier{}
	}
	return &API{
		slices:            slices,
		verifier:          verifier,
		limiters:          defaultRateLimiters(),
		concurrency:       defaultConcurrencyLimiters(),
		trustProxyHeaders: envBool("TRUST_PROXY_HEADERS", false),
		trustedProxyNets:  parseTrustedProxyCIDRs(envLookup("TRUSTED_PROXY_CIDRS")),
		webhookSecret:     []byte(strings.TrimSpace(envLookup("WEBHOOK_HMAC_SECRET"))),
		webhookTolerance:  5 * time.Minute,
		environment:       strings.ToLower(strings.TrimSpace(envLookup("APP_ENV"))),
	}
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
	for _, route := range api.routeCatalog() {
		mux.Handle(route.Method+" "+route.Path, api.applyRoutePolicy(route))
	}
}

func (api *API) applyRoutePolicy(route Route) http.Handler {
	handler := route.Handler
	if route.TrafficClass == TrafficWebhook {
		handler = api.requireWebhookSignature(handler)
	}
	if route.IdempotencyRequired {
		handler = requireIdempotencyKey(handler)
	}
	if route.TrafficClass != TrafficUnmetered {
		handler = api.limitConcurrency(route.TrafficClass, handler)
		handler = api.rateLimit(route.TrafficClass, handler)
	}
	switch route.Auth {
	case AuthAny:
		handler = api.requireAny(handler)
	case AuthOwner:
		handler = api.requireOwner(handler)
	case AuthAdmin:
		handler = api.requireAdmin(handler)
	}
	if route.MaxBodyBytes > 0 {
		handler = maxBodyBytes(route.MaxBodyBytes, handler)
	}
	if route.Timeout > 0 {
		handler = requestTimeout(route.Timeout, handler)
	}
	return cachePolicy(route.CacheControl, handler)
}

func defaultConcurrencyLimiters() map[TrafficClass]*concurrencyLimiter {
	return map[TrafficClass]*concurrencyLimiter{
		TrafficHealth:      newConcurrencyLimiter(envInt("CONCURRENCY_HEALTH", 1000)),
		TrafficPublicRead:  newConcurrencyLimiter(envInt("CONCURRENCY_PUBLIC_READ", 500)),
		TrafficPublicWrite: newConcurrencyLimiter(envInt("CONCURRENCY_PUBLIC_WRITE", 100)),
		TrafficOwnerRead:   newConcurrencyLimiter(envInt("CONCURRENCY_OWNER_READ", 300)),
		TrafficOwnerWrite:  newConcurrencyLimiter(envInt("CONCURRENCY_OWNER_WRITE", 150)),
		TrafficCompute:     newConcurrencyLimiter(envInt("CONCURRENCY_COMPUTE", 25)),
		TrafficPayment:     newConcurrencyLimiter(envInt("CONCURRENCY_PAYMENT", 50)),
		TrafficWebhook:     newConcurrencyLimiter(envInt("CONCURRENCY_WEBHOOK", 300)),
		TrafficAdminRead:   newConcurrencyLimiter(envInt("CONCURRENCY_ADMIN_READ", 200)),
		TrafficAdminWrite:  newConcurrencyLimiter(envInt("CONCURRENCY_ADMIN_WRITE", 100)),
	}
}

func defaultRateLimiters() map[TrafficClass]*rateLimiter {
	return map[TrafficClass]*rateLimiter{
		TrafficHealth:      newRateLimiter(envInt("RATE_LIMIT_HEALTH_PER_MINUTE", 6000), time.Minute),
		TrafficPublicRead:  newRateLimiter(envInt("RATE_LIMIT_PUBLIC_READ_PER_MINUTE", 600), time.Minute),
		TrafficPublicWrite: newRateLimiter(envInt("RATE_LIMIT_PUBLIC_WRITE_PER_MINUTE", 30), time.Minute),
		TrafficOwnerRead:   newRateLimiter(envInt("RATE_LIMIT_OWNER_READ_PER_MINUTE", 1200), time.Minute),
		TrafficOwnerWrite:  newRateLimiter(envInt("RATE_LIMIT_OWNER_WRITE_PER_MINUTE", 240), time.Minute),
		TrafficCompute:     newRateLimiter(envInt("RATE_LIMIT_COMPUTE_PER_MINUTE", 12), time.Minute),
		TrafficPayment:     newRateLimiter(envInt("RATE_LIMIT_PAYMENT_PER_MINUTE", 60), time.Minute),
		TrafficWebhook:     newRateLimiter(envInt("RATE_LIMIT_WEBHOOK_PER_MINUTE", 1200), time.Minute),
		TrafficAdminRead:   newRateLimiter(envInt("RATE_LIMIT_ADMIN_READ_PER_MINUTE", 1200), time.Minute),
		TrafficAdminWrite:  newRateLimiter(envInt("RATE_LIMIT_ADMIN_WRITE_PER_MINUTE", 240), time.Minute),
	}
}

func envBool(key string, fallback bool) bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if value == "" {
		return fallback
	}
	return value == "1" || value == "true" || value == "yes" || value == "on"
}

func envLookup(key string) string {
	return os.Getenv(key)
}
