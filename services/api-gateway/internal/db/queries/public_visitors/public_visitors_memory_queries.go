package public_visitors

import memory "github.com/cryptogate/realestate/services/api-gateway/internal/db/memory"

// PublicVisitorsQueries is the data layer owned by the public_visitors API slice.
type PublicVisitorsQueries struct {
	*memory.Store
}

func NewPublicVisitorsQueries(store *memory.Store) *PublicVisitorsQueries {
	return &PublicVisitorsQueries{Store: store}
}
