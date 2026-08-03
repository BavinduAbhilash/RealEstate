package public_leads

import storage "github.com/cryptogate/realestate/services/lead-service/internal/db/queries/leads"

// PublicLeadsQueries is the database layer owned by the public_leads API slice.
type PublicLeadsQueries struct {
	*storage.PostgresLeadRepository
}

func NewPublicLeadsQueries(repository *storage.PostgresLeadRepository) *PublicLeadsQueries {
	return &PublicLeadsQueries{PostgresLeadRepository: repository}
}
