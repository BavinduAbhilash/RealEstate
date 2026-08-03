package public_tours

import domain "github.com/cryptogate/realestate/services/tour-service/internal/logic/tours"

// PublicToursLogic is the independently composable logic layer for the public_tours API.
type PublicToursLogic struct {
	*domain.TourUseCases
}

func NewPublicToursLogic(store domain.Store) *PublicToursLogic {
	return &PublicToursLogic{TourUseCases: domain.NewTourUseCases(store)}
}
