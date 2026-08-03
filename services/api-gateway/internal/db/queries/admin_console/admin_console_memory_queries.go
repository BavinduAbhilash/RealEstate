package admin_console

import memory "github.com/cryptogate/realestate/services/api-gateway/internal/db/memory"

// AdminConsoleQueries is the data layer owned by the admin_console API slice.
type AdminConsoleQueries struct {
	*memory.Store
}

func NewAdminConsoleQueries(store *memory.Store) *AdminConsoleQueries {
	return &AdminConsoleQueries{Store: store}
}
