package admin_tour_jobs

import storage "github.com/cryptogate/realestate/services/admin-service/internal/db/queries/admin"

// AdminTourJobsQueries is the database layer owned by the admin_tour_jobs API slice.
type AdminTourJobsQueries struct {
	*storage.PostgresAdminRepository
}

func NewAdminTourJobsQueries(repository *storage.PostgresAdminRepository) *AdminTourJobsQueries {
	return &AdminTourJobsQueries{PostgresAdminRepository: repository}
}
