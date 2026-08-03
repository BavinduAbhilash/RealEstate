package admin_users

import domain "github.com/cryptogate/realestate/services/user-service/internal/logic/users"

// AdminUsersLogic is the independently composable logic layer for the admin_users API.
type AdminUsersLogic struct {
	*domain.UserUseCases
}

func NewAdminUsersLogic(store domain.Store) *AdminUsersLogic {
	return &AdminUsersLogic{UserUseCases: domain.NewUserUseCases(store)}
}
