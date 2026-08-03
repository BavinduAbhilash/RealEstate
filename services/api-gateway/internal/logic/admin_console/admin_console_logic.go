package admin_console

import gateway "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"

// AdminConsoleLogic is the independently composable logic layer for the admin_console API.
type AdminConsoleLogic struct {
	*gateway.GatewayRuntime
}

func NewAdminConsoleLogic(runtime *gateway.GatewayRuntime) *AdminConsoleLogic {
	return &AdminConsoleLogic{GatewayRuntime: runtime}
}
