package public_visitors

import gateway "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"

// PublicVisitorsLogic is the independently composable logic layer for the public_visitors API.
type PublicVisitorsLogic struct {
	*gateway.GatewayRuntime
}

func NewPublicVisitorsLogic(runtime *gateway.GatewayRuntime) *PublicVisitorsLogic {
	return &PublicVisitorsLogic{GatewayRuntime: runtime}
}
