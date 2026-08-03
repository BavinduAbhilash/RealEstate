package owner_listings_media

import memory "github.com/cryptogate/realestate/services/api-gateway/internal/db/memory"

// OwnerListingsMediaQueries is the data layer owned by the owner_listings_media API slice.
type OwnerListingsMediaQueries struct {
	*memory.Store
}

func NewOwnerListingsMediaQueries(store *memory.Store) *OwnerListingsMediaQueries {
	return &OwnerListingsMediaQueries{Store: store}
}
