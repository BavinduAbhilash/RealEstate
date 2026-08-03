package owner_tour_graph

import storage "github.com/cryptogate/realestate/services/walking-point-service/internal/db/queries/tourgraph"

// OwnerTourGraphQueries is the database layer owned by the owner_tour_graph API slice.
type OwnerTourGraphQueries struct {
	*storage.PostgresWalkingRepository
}

func NewOwnerTourGraphQueries(repository *storage.PostgresWalkingRepository) *OwnerTourGraphQueries {
	return &OwnerTourGraphQueries{PostgresWalkingRepository: repository}
}
