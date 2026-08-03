package public_tours

import storage "github.com/cryptogate/realestate/services/tour-service/internal/db/queries/tours"

// PublicToursQueries is the database layer owned by the public_tours API slice.
type PublicToursQueries struct {
	*storage.PostgresTourJobRepository
}

func NewPublicToursQueries(repository *storage.PostgresTourJobRepository) *PublicToursQueries {
	return &PublicToursQueries{PostgresTourJobRepository: repository}
}
