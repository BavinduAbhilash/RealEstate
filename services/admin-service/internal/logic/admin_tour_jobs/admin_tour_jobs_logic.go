package admin_tour_jobs

import domain "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin"

// AdminTourJobsLogic is the independently composable logic layer for the admin_tour_jobs API.
type AdminTourJobsLogic struct {
	*domain.AdminUseCases
}

func NewAdminTourJobsLogic(store domain.Store) *AdminTourJobsLogic {
	return &AdminTourJobsLogic{AdminUseCases: domain.NewAdminUseCases(store)}
}
