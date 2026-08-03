package admin_listings

import domain "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin"

// AdminListingsLogic is the independently composable logic layer for the admin_listings API.
type AdminListingsLogic struct {
	*domain.AdminUseCases
}

func NewAdminListingsLogic(store domain.Store) *AdminListingsLogic {
	return &AdminListingsLogic{AdminUseCases: domain.NewAdminUseCases(store)}
}
