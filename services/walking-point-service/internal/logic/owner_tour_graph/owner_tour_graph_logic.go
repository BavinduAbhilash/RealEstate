package owner_tour_graph

import domain "github.com/cryptogate/realestate/services/walking-point-service/internal/logic/tourgraph"

// OwnerTourGraphLogic is the independently composable logic layer for the owner_tour_graph API.
type OwnerTourGraphLogic struct {
	*domain.TourGraphUseCases
}

func NewOwnerTourGraphLogic(store domain.Store) *OwnerTourGraphLogic {
	return &OwnerTourGraphLogic{TourGraphUseCases: domain.NewTourGraphUseCases(store)}
}
