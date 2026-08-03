package owner_payments_tours

import gateway "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"

// OwnerPaymentsToursLogic is the independently composable logic layer for the owner_payments_tours API.
type OwnerPaymentsToursLogic struct {
	*gateway.GatewayRuntime
}

func NewOwnerPaymentsToursLogic(runtime *gateway.GatewayRuntime) *OwnerPaymentsToursLogic {
	return &OwnerPaymentsToursLogic{GatewayRuntime: runtime}
}
