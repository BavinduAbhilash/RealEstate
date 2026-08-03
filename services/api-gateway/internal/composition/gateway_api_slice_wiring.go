package composition

import (
	gatewayapi "github.com/cryptogate/realestate/services/api-gateway/internal/api"
	adminhandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/admin_console/handlers"
	listinghandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_listings_media/handlers"
	paymenthandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_payments_tours/handlers"
	verificationhandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_verification_leads_analytics/handlers"
	webhookhandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/payment_webhooks/handlers"
	publichandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/public_visitors/handlers"
	systemhandlers "github.com/cryptogate/realestate/services/api-gateway/internal/api/system/handlers"
	gatewayauth "github.com/cryptogate/realestate/services/api-gateway/internal/auth"
	"github.com/cryptogate/realestate/services/api-gateway/internal/db/memory"
	adminqueries "github.com/cryptogate/realestate/services/api-gateway/internal/db/queries/admin_console"
	listingqueries "github.com/cryptogate/realestate/services/api-gateway/internal/db/queries/owner_listings_media"
	paymentqueries "github.com/cryptogate/realestate/services/api-gateway/internal/db/queries/owner_payments_tours"
	verificationqueries "github.com/cryptogate/realestate/services/api-gateway/internal/db/queries/owner_verification_leads_analytics"
	webhookqueries "github.com/cryptogate/realestate/services/api-gateway/internal/db/queries/payment_webhooks"
	publicqueries "github.com/cryptogate/realestate/services/api-gateway/internal/db/queries/public_visitors"
	systemqueries "github.com/cryptogate/realestate/services/api-gateway/internal/db/queries/system"
	adminlogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/admin_console"
	listinglogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/owner_listings_media"
	paymentlogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/owner_payments_tours"
	verificationlogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/owner_verification_leads_analytics"
	webhooklogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/payment_webhooks"
	publiclogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/public_visitors"
	systemlogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/system"
)

// ComposeGatewayAPISlices wires every gateway API through its same-named
// transport, logic, and query packages while sharing one development datastore.
func ComposeGatewayAPISlices(verifier gatewayauth.Verifier) *gatewayapi.API {
	store := memory.NewStore()
	adminStore := adminqueries.NewAdminConsoleQueries(store)
	listingStore := listingqueries.NewOwnerListingsMediaQueries(store)
	paymentStore := paymentqueries.NewOwnerPaymentsToursQueries(store)
	verificationStore := verificationqueries.NewOwnerVerificationLeadsAnalyticsQueries(store)
	webhookStore := webhookqueries.NewPaymentWebhooksQueries(store)
	publicStore := publicqueries.NewPublicVisitorsQueries(store)
	systemStore := systemqueries.NewSystemQueries(store)

	return gatewayapi.NewAPIWithSlices(verifier, gatewayapi.GatewayAPISlices{
		AdminConsole:                    adminhandlers.NewAdminConsoleHandlers(adminlogic.NewAdminConsoleLogic(adminStore.Store)),
		OwnerListingsMedia:              listinghandlers.NewOwnerListingsMediaHandlers(listinglogic.NewOwnerListingsMediaLogic(listingStore.Store)),
		OwnerPaymentsTours:              paymenthandlers.NewOwnerPaymentsToursHandlers(paymentlogic.NewOwnerPaymentsToursLogic(paymentStore.Store)),
		OwnerVerificationLeadsAnalytics: verificationhandlers.NewOwnerVerificationLeadsAnalyticsHandlers(verificationlogic.NewOwnerVerificationLeadsAnalyticsLogic(verificationStore.Store)),
		PaymentWebhooks:                 webhookhandlers.NewPaymentWebhooksHandlers(webhooklogic.NewPaymentWebhooksLogic(webhookStore.Store)),
		PublicVisitors:                  publichandlers.NewPublicVisitorsHandlers(publiclogic.NewPublicVisitorsLogic(publicStore.Store)),
		System:                          systemhandlers.NewSystemHandlers(systemlogic.NewSystemLogic(systemStore.Store)),
	})
}
