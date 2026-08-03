package composition

import (
	api "github.com/cryptogate/realestate/services/lead-service/internal/api"
	storage "github.com/cryptogate/realestate/services/lead-service/internal/db/queries/leads"
	ownerleadsdb "github.com/cryptogate/realestate/services/lead-service/internal/db/queries/owner_leads"
	publicleadsdb "github.com/cryptogate/realestate/services/lead-service/internal/db/queries/public_leads"
	ownerleadslogic "github.com/cryptogate/realestate/services/lead-service/internal/logic/owner_leads"
	publicleadslogic "github.com/cryptogate/realestate/services/lead-service/internal/logic/public_leads"
)

// ComposeLeadAPISlices wires matching API, logic, and database slices without hiding them in a generic service.
func ComposeLeadAPISlices(repository *storage.PostgresLeadRepository) *api.API {
	ownerLeadsQueries := ownerleadsdb.NewOwnerLeadsQueries(repository)
	ownerLeadsLogic := ownerleadslogic.NewOwnerLeadsLogic(ownerLeadsQueries)
	publicLeadsQueries := publicleadsdb.NewPublicLeadsQueries(repository)
	publicLeadsLogic := publicleadslogic.NewPublicLeadsLogic(publicLeadsQueries)
	return api.New(ownerLeadsLogic, publicLeadsLogic)
}
