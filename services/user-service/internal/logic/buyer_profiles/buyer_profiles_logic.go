package buyer_profiles

import domain "github.com/cryptogate/realestate/services/user-service/internal/logic/users"

// BuyerProfilesLogic is the independently composable logic layer for the buyer_profiles API.
type BuyerProfilesLogic struct {
	*domain.UserUseCases
}

func NewBuyerProfilesLogic(store domain.Store) *BuyerProfilesLogic {
	return &BuyerProfilesLogic{UserUseCases: domain.NewUserUseCases(store)}
}
