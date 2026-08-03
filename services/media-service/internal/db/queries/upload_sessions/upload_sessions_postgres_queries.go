package upload_sessions

import storage "github.com/cryptogate/realestate/services/media-service/internal/db/queries/media"

// UploadSessionsQueries is the database layer owned by the upload_sessions API slice.
type UploadSessionsQueries struct {
	*storage.PostgresMediaRepository
}

func NewUploadSessionsQueries(repository *storage.PostgresMediaRepository) *UploadSessionsQueries {
	return &UploadSessionsQueries{PostgresMediaRepository: repository}
}
