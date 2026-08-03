package composition

import (
	api "github.com/cryptogate/realestate/services/listing-service/internal/api"
	storage "github.com/cryptogate/realestate/services/listing-service/internal/db/queries/listings"
	ownerlistingsdb "github.com/cryptogate/realestate/services/listing-service/internal/db/queries/owner_listings"
	publiclistingsdb "github.com/cryptogate/realestate/services/listing-service/internal/db/queries/public_listings"
	ownerlistingslogic "github.com/cryptogate/realestate/services/listing-service/internal/logic/owner_listings"
	publiclistingslogic "github.com/cryptogate/realestate/services/listing-service/internal/logic/public_listings"
)

// ComposeListingAPISlices wires matching API, logic, and database slices without hiding them in a generic service.
func ComposeListingAPISlices(repository *storage.PostgresListingRepository) *api.API {
	ownerListingsQueries := ownerlistingsdb.NewOwnerListingsQueries(repository)
	ownerListingsLogic := ownerlistingslogic.NewOwnerListingsLogic(ownerListingsQueries)
	publicListingsQueries := publiclistingsdb.NewPublicListingsQueries(repository)
	publicListingsLogic := publiclistingslogic.NewPublicListingsLogic(publicListingsQueries)
	return api.New(ownerListingsLogic, publicListingsLogic)
}
