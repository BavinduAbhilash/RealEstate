package composition

import (
	api "github.com/cryptogate/realestate/services/user-service/internal/api"
	adminusersdb "github.com/cryptogate/realestate/services/user-service/internal/db/queries/admin_users"
	authusersdb "github.com/cryptogate/realestate/services/user-service/internal/db/queries/auth_users"
	buyerprofilesdb "github.com/cryptogate/realestate/services/user-service/internal/db/queries/buyer_profiles"
	ownerprofilesdb "github.com/cryptogate/realestate/services/user-service/internal/db/queries/owner_profiles"
	storage "github.com/cryptogate/realestate/services/user-service/internal/db/queries/users"
	adminuserslogic "github.com/cryptogate/realestate/services/user-service/internal/logic/admin_users"
	authuserslogic "github.com/cryptogate/realestate/services/user-service/internal/logic/auth_users"
	buyerprofileslogic "github.com/cryptogate/realestate/services/user-service/internal/logic/buyer_profiles"
	ownerprofileslogic "github.com/cryptogate/realestate/services/user-service/internal/logic/owner_profiles"
)

// ComposeUserAPISlices wires matching API, logic, and database slices without hiding them in a generic service.
func ComposeUserAPISlices(repository *storage.PostgresUserRepository) *api.API {
	adminUsersQueries := adminusersdb.NewAdminUsersQueries(repository)
	adminUsersLogic := adminuserslogic.NewAdminUsersLogic(adminUsersQueries)
	authUsersQueries := authusersdb.NewAuthUsersQueries(repository)
	authUsersLogic := authuserslogic.NewAuthUsersLogic(authUsersQueries)
	buyerProfilesQueries := buyerprofilesdb.NewBuyerProfilesQueries(repository)
	buyerProfilesLogic := buyerprofileslogic.NewBuyerProfilesLogic(buyerProfilesQueries)
	ownerProfilesQueries := ownerprofilesdb.NewOwnerProfilesQueries(repository)
	ownerProfilesLogic := ownerprofileslogic.NewOwnerProfilesLogic(ownerProfilesQueries)
	return api.New(adminUsersLogic, authUsersLogic, buyerProfilesLogic, ownerProfilesLogic)
}
