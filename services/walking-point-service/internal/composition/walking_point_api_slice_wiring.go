package composition

import (
	api "github.com/cryptogate/realestate/services/walking-point-service/internal/api"
	ownertourgraphdb "github.com/cryptogate/realestate/services/walking-point-service/internal/db/queries/owner_tour_graph"
	storage "github.com/cryptogate/realestate/services/walking-point-service/internal/db/queries/tourgraph"
	ownertourgraphlogic "github.com/cryptogate/realestate/services/walking-point-service/internal/logic/owner_tour_graph"
)

// ComposeWalkingPointAPISlices wires matching API, logic, and database slices without hiding them in a generic service.
func ComposeWalkingPointAPISlices(repository *storage.PostgresWalkingRepository) *api.API {
	ownerTourGraphQueries := ownertourgraphdb.NewOwnerTourGraphQueries(repository)
	ownerTourGraphLogic := ownertourgraphlogic.NewOwnerTourGraphLogic(ownerTourGraphQueries)
	return api.New(ownerTourGraphLogic)
}
