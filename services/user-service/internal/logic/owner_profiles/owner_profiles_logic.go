package owner_profiles

import domain "github.com/cryptogate/realestate/services/user-service/internal/logic/users"

// OwnerProfilesLogic is the independently composable logic layer for the owner_profiles API.
type OwnerProfilesLogic struct {
	*domain.UserUseCases
}

func NewOwnerProfilesLogic(store domain.Store) *OwnerProfilesLogic {
	return &OwnerProfilesLogic{UserUseCases: domain.NewUserUseCases(store)}
}
