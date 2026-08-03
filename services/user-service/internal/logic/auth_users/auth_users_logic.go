package auth_users

import domain "github.com/cryptogate/realestate/services/user-service/internal/logic/users"

// AuthUsersLogic is the independently composable logic layer for the auth_users API.
type AuthUsersLogic struct {
	*domain.UserUseCases
}

func NewAuthUsersLogic(store domain.Store) *AuthUsersLogic {
	return &AuthUsersLogic{UserUseCases: domain.NewUserUseCases(store)}
}
