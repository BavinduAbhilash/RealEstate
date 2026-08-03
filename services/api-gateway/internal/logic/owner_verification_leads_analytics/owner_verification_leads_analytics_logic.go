package owner_verification_leads_analytics

import gateway "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"

// OwnerVerificationLeadsAnalyticsLogic is the independently composable logic layer for the owner_verification_leads_analytics API.
type OwnerVerificationLeadsAnalyticsLogic struct {
	*gateway.GatewayRuntime
}

func NewOwnerVerificationLeadsAnalyticsLogic(runtime *gateway.GatewayRuntime) *OwnerVerificationLeadsAnalyticsLogic {
	return &OwnerVerificationLeadsAnalyticsLogic{GatewayRuntime: runtime}
}
