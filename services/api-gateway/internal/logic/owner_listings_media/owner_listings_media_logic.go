package owner_listings_media

import gateway "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"

// OwnerListingsMediaLogic is the independently composable logic layer for the owner_listings_media API.
type OwnerListingsMediaLogic struct {
	*gateway.GatewayRuntime
}

func NewOwnerListingsMediaLogic(runtime *gateway.GatewayRuntime) *OwnerListingsMediaLogic {
	return &OwnerListingsMediaLogic{GatewayRuntime: runtime}
}
