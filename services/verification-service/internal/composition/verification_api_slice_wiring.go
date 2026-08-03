package composition

import (
	api "github.com/cryptogate/realestate/services/verification-service/internal/api"
	adminverificationdb "github.com/cryptogate/realestate/services/verification-service/internal/db/queries/admin_verification"
	ownerverificationdb "github.com/cryptogate/realestate/services/verification-service/internal/db/queries/owner_verification"
	publictrustscoresdb "github.com/cryptogate/realestate/services/verification-service/internal/db/queries/public_trust_scores"
	storage "github.com/cryptogate/realestate/services/verification-service/internal/db/queries/verification"
	adminverificationlogic "github.com/cryptogate/realestate/services/verification-service/internal/logic/admin_verification"
	ownerverificationlogic "github.com/cryptogate/realestate/services/verification-service/internal/logic/owner_verification"
	publictrustscoreslogic "github.com/cryptogate/realestate/services/verification-service/internal/logic/public_trust_scores"
)

// ComposeVerificationAPISlices wires matching API, logic, and database slices without hiding them in a generic service.
func ComposeVerificationAPISlices(repository *storage.PostgresVerificationRepository) *api.API {
	adminVerificationQueries := adminverificationdb.NewAdminVerificationQueries(repository)
	adminVerificationLogic := adminverificationlogic.NewAdminVerificationLogic(adminVerificationQueries)
	ownerVerificationQueries := ownerverificationdb.NewOwnerVerificationQueries(repository)
	ownerVerificationLogic := ownerverificationlogic.NewOwnerVerificationLogic(ownerVerificationQueries)
	publicTrustScoresQueries := publictrustscoresdb.NewPublicTrustScoresQueries(repository)
	publicTrustScoresLogic := publictrustscoreslogic.NewPublicTrustScoresLogic(publicTrustScoresQueries)
	return api.New(adminVerificationLogic, ownerVerificationLogic, publicTrustScoresLogic)
}
