package owner_leads

import storage "github.com/cryptogate/realestate/services/lead-service/internal/db/queries/leads"

// OwnerLeadsQueries is the database layer owned by the owner_leads API slice.
type OwnerLeadsQueries struct {
	*storage.PostgresLeadRepository
}

func NewOwnerLeadsQueries(repository *storage.PostgresLeadRepository) *OwnerLeadsQueries {
	return &OwnerLeadsQueries{PostgresLeadRepository: repository}
}
