package owner_tour_jobs

import storage "github.com/cryptogate/realestate/services/tour-service/internal/db/queries/tours"

// OwnerTourJobsQueries is the database layer owned by the owner_tour_jobs API slice.
type OwnerTourJobsQueries struct {
	*storage.PostgresTourJobRepository
}

func NewOwnerTourJobsQueries(repository *storage.PostgresTourJobRepository) *OwnerTourJobsQueries {
	return &OwnerTourJobsQueries{PostgresTourJobRepository: repository}
}
