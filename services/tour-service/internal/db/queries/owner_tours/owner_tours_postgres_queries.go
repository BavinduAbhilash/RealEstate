package owner_tours

import storage "github.com/cryptogate/realestate/services/tour-service/internal/db/queries/tours"

// OwnerToursQueries is the database layer owned by the owner_tours API slice.
type OwnerToursQueries struct {
	*storage.PostgresTourJobRepository
}

func NewOwnerToursQueries(repository *storage.PostgresTourJobRepository) *OwnerToursQueries {
	return &OwnerToursQueries{PostgresTourJobRepository: repository}
}
