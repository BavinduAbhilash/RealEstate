package system

import memory "github.com/cryptogate/realestate/services/api-gateway/internal/db/memory"

// SystemQueries is the data layer owned by the system API slice.
type SystemQueries struct {
	*memory.Store
}

func NewSystemQueries(store *memory.Store) *SystemQueries {
	return &SystemQueries{Store: store}
}
