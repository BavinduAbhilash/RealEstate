package system

import gateway "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"

// SystemLogic is the independently composable logic layer for the system API.
type SystemLogic struct {
	*gateway.GatewayRuntime
}

func NewSystemLogic(runtime *gateway.GatewayRuntime) *SystemLogic {
	return &SystemLogic{GatewayRuntime: runtime}
}
