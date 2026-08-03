package owner_tours

import domain "github.com/cryptogate/realestate/services/tour-service/internal/logic/tours"

// OwnerToursLogic is the independently composable logic layer for the owner_tours API.
type OwnerToursLogic struct {
	*domain.TourUseCases
}

func NewOwnerToursLogic(store domain.Store) *OwnerToursLogic {
	return &OwnerToursLogic{TourUseCases: domain.NewTourUseCases(store)}
}
