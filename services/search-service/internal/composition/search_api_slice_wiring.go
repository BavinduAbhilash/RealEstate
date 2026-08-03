package composition

import (
	api "github.com/cryptogate/realestate/services/search-service/internal/api"
	storage "github.com/cryptogate/realestate/services/search-service/internal/db/queries/listings"
	publiclistingsearchdb "github.com/cryptogate/realestate/services/search-service/internal/db/queries/public_listing_search"
	publiclistingsearchlogic "github.com/cryptogate/realestate/services/search-service/internal/logic/public_listing_search"
)

// ComposeSearchAPISlices wires matching API, logic, and database slices without hiding them in a generic service.
func ComposeSearchAPISlices(repository *storage.SearchAdapter) *api.API {
	publicListingSearchQueries := publiclistingsearchdb.NewPublicListingSearchQueries(repository)
	publicListingSearchLogic := publiclistingsearchlogic.NewPublicListingSearchLogic(publicListingSearchQueries)
	return api.New(publicListingSearchLogic)
}
