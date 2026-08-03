package composition

import (
	api "github.com/cryptogate/realestate/services/tour-service/internal/api"
	ownertourjobsdb "github.com/cryptogate/realestate/services/tour-service/internal/db/queries/owner_tour_jobs"
	ownertoursdb "github.com/cryptogate/realestate/services/tour-service/internal/db/queries/owner_tours"
	publictoursdb "github.com/cryptogate/realestate/services/tour-service/internal/db/queries/public_tours"
	storage "github.com/cryptogate/realestate/services/tour-service/internal/db/queries/tours"
	ownertourjobslogic "github.com/cryptogate/realestate/services/tour-service/internal/logic/owner_tour_jobs"
	ownertourslogic "github.com/cryptogate/realestate/services/tour-service/internal/logic/owner_tours"
	publictourslogic "github.com/cryptogate/realestate/services/tour-service/internal/logic/public_tours"
)

// ComposeTourAPISlices wires matching API, logic, and database slices without hiding them in a generic service.
func ComposeTourAPISlices(repository *storage.PostgresTourJobRepository) *api.API {
	ownerTourJobsQueries := ownertourjobsdb.NewOwnerTourJobsQueries(repository)
	ownerTourJobsLogic := ownertourjobslogic.NewOwnerTourJobsLogic(ownerTourJobsQueries)
	ownerToursQueries := ownertoursdb.NewOwnerToursQueries(repository)
	ownerToursLogic := ownertourslogic.NewOwnerToursLogic(ownerToursQueries)
	publicToursQueries := publictoursdb.NewPublicToursQueries(repository)
	publicToursLogic := publictourslogic.NewPublicToursLogic(publicToursQueries)
	return api.New(ownerTourJobsLogic, ownerToursLogic, publicToursLogic)
}
