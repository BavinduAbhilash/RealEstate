package admin_users

import domain "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin"

// AdminUsersLogic is the independently composable logic layer for the admin_users API.
type AdminUsersLogic struct {
	*domain.AdminUseCases
}

func NewAdminUsersLogic(store domain.Store) *AdminUsersLogic {
	return &AdminUsersLogic{AdminUseCases: domain.NewAdminUseCases(store)}
}
