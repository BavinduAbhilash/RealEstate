package owner_payments_tours

import memory "github.com/cryptogate/realestate/services/api-gateway/internal/db/memory"

// OwnerPaymentsToursQueries is the data layer owned by the owner_payments_tours API slice.
type OwnerPaymentsToursQueries struct {
	*memory.Store
}

func NewOwnerPaymentsToursQueries(store *memory.Store) *OwnerPaymentsToursQueries {
	return &OwnerPaymentsToursQueries{Store: store}
}
