package owner_tour_jobs

import domain "github.com/cryptogate/realestate/services/tour-service/internal/logic/tours"

// OwnerTourJobsLogic is the independently composable logic layer for the owner_tour_jobs API.
type OwnerTourJobsLogic struct {
	*domain.TourUseCases
}

func NewOwnerTourJobsLogic(store domain.Store) *OwnerTourJobsLogic {
	return &OwnerTourJobsLogic{TourUseCases: domain.NewTourUseCases(store)}
}
