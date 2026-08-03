package reconstructiondb

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"path"
	"strings"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/services/reconstruction-service/internal/provider"
	"github.com/google/uuid"
)

type EventOutbox interface {
	Add(ctx context.Context, envelope events.Envelope) error
}

type PostgresReconstructionRepository struct {
	db               *sql.DB
	outbox           EventOutbox
	provider         provider.ReconstructionProvider
	artifactIngestor ArtifactIngestor
}

type ArtifactIngestor interface {
	Ingest(ctx context.Context, providerJobID string, assets *provider.ReconstructionAssets) (*provider.ReconstructionAssets, error)
}

func NewPostgresReconstructionRepository(db *sql.DB, outbox EventOutbox, provider provider.ReconstructionProvider) *PostgresReconstructionRepository {
	return &PostgresReconstructionRepository{db: db, outbox: outbox, provider: provider}
}

func (r *PostgresReconstructionRepository) UseArtifactIngestor(ingestor ArtifactIngestor) *PostgresReconstructionRepository {
	r.artifactIngestor = ingestor
	return r
}

func (r *PostgresReconstructionRepository) StartForPaymentEvent(ctx context.Context, envelope events.Envelope) error {
	orderID, _ := envelope.Payload["payment_order_id"].(string)
	if orderID == "" {
		return nil
	}
	job, err := r.findPaidTourJob(ctx, orderID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}
	if job.Purpose != "ai_tour" {
		return nil
	}
	reconstructionJob, err := r.provider.CreateJob(ctx, provider.CreateReconstructionJobInput{
		TourJobID:     job.TourJobID,
		PropertyID:    job.PropertyID,
		VideoAssetURL: job.VideoStoragePath,
		Metadata:      map[string]string{"payment_order_id": orderID},
	})
	if err != nil {
		return err
	}
	if err := r.saveSubmittedReconstruction(ctx, job, reconstructionJob); err != nil {
		return err
	}
	r.publish(ctx, events.ReconstructionJobCreatedV1, map[string]any{"tour_job_id": job.TourJobID, "provider_job_id": reconstructionJob.ProviderJobID})
	return nil
}

func (r *PostgresReconstructionRepository) saveSubmittedReconstruction(ctx context.Context, job *TourJobForReconstruction, reconstructionJob *provider.ReconstructionJob) error {
	requestPayload, _ := json.Marshal(map[string]any{
		"video_media_asset_id": job.VideoMediaAssetID,
		"video_storage_path":   job.VideoStoragePath,
	})
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		UPDATE tour.tour_jobs
		SET status = 'reconstructing', started_at = coalesce(started_at, now()), updated_at = now()
		WHERE id = $1
	`, job.TourJobID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO reconstruction.provider_jobs (
			id, tour_job_id, provider_name, provider_job_id, status, request_payload, response_payload, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6::jsonb,'{}'::jsonb,now(),now())
		ON CONFLICT (provider_name, provider_job_id) DO UPDATE
		SET status = EXCLUDED.status,
			request_payload = EXCLUDED.request_payload,
			error_message = NULL,
			updated_at = now()
	`, uuid.NewString(), job.TourJobID, reconstructionJob.ProviderName, reconstructionJob.ProviderJobID, reconstructionJob.Status, string(requestPayload)); err != nil {
		return fmt.Errorf("insert reconstruction provider job: %w", err)
	}
	return tx.Commit()
}

// ProcessPending advances durable provider jobs independently of the request
// that created them. KIRI training can take many minutes, so completion must be
// restart-safe and must not hold a payment event open.
func (r *PostgresReconstructionRepository) ProcessPending(ctx context.Context, limit int) error {
	if limit <= 0 {
		limit = 10
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id::text, tour_job_id::text, provider_name, provider_job_id, status
		FROM reconstruction.provider_jobs
		WHERE status IN ('queued','uploading','processing')
		ORDER BY updated_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return err
	}
	defer rows.Close()
	targets := []pendingProviderJob{}
	for rows.Next() {
		var target pendingProviderJob
		if err := rows.Scan(&target.ID, &target.TourJobID, &target.ProviderName, &target.ProviderJobID, &target.Status); err != nil {
			return err
		}
		targets = append(targets, target)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, target := range targets {
		if err := r.processPendingJob(ctx, target); err != nil {
			_ = r.recordPollingError(ctx, target.ID, err)
		}
	}
	return nil
}

func (r *PostgresReconstructionRepository) processPendingJob(ctx context.Context, target pendingProviderJob) error {
	statusResult, err := r.provider.GetJobStatus(ctx, target.ProviderJobID)
	if err != nil {
		return err
	}
	switch statusResult.Status {
	case "queued", "uploading", "processing":
		_, err = r.db.ExecContext(ctx, `
			UPDATE reconstruction.provider_jobs
			SET status = $2, error_message = NULL, updated_at = now()
			WHERE id = $1 AND status IN ('queued','uploading','processing')
		`, target.ID, statusResult.Status)
		return err
	case "completed":
		assets, assetErr := r.provider.GetAssets(ctx, target.ProviderJobID)
		if assetErr != nil {
			return assetErr
		}
		if r.artifactIngestor != nil {
			ingested, ingestErr := r.artifactIngestor.Ingest(ctx, target.ProviderJobID, assets)
			if ingestErr != nil {
				if ingested != nil && ingested.Validation != nil && !ingested.Validation.Passed {
					return r.markReconstructionFailed(ctx, target, "completed", ingestErr.Error())
				}
				return ingestErr
			}
			assets = ingested
		}
		job, findErr := r.findTourJobByID(ctx, target.TourJobID)
		if findErr != nil {
			return findErr
		}
		reconstructionJob := &provider.ReconstructionJob{
			ProviderName:  target.ProviderName,
			ProviderJobID: target.ProviderJobID,
			Status:        "completed",
		}
		if saveErr := r.saveCompletedReconstruction(ctx, job, reconstructionJob, assets); saveErr != nil {
			return saveErr
		}
		r.publish(ctx, events.ReconstructionCompletedV1, map[string]any{
			"tour_job_id": target.TourJobID, "provider_job_id": target.ProviderJobID, "quality_status": "pending_review",
		})
		return nil
	case "failed", "expired":
		reason := statusResult.ErrorMessage
		if reason == "" {
			reason = "reconstruction provider returned " + statusResult.Status
		}
		return r.markReconstructionFailed(ctx, target, statusResult.Status, reason)
	default:
		return fmt.Errorf("unsupported provider status %q", statusResult.Status)
	}
}

func (r *PostgresReconstructionRepository) findTourJobByID(ctx context.Context, tourJobID string) (*TourJobForReconstruction, error) {
	item := &TourJobForReconstruction{}
	err := r.db.QueryRowContext(ctx, `
		SELECT j.id::text, j.property_id::text, j.video_media_asset_id::text, coalesce(m.storage_path,''), coalesce(o.purpose,'')
		FROM tour.tour_jobs j
		LEFT JOIN media.media_assets m ON m.id = j.video_media_asset_id
		LEFT JOIN payment.payment_orders o ON o.id = j.payment_order_id
		WHERE j.id = $1
	`, tourJobID).Scan(&item.TourJobID, &item.PropertyID, &item.VideoMediaAssetID, &item.VideoStoragePath, &item.Purpose)
	return item, err
}

func (r *PostgresReconstructionRepository) recordPollingError(ctx context.Context, rowID string, pollingErr error) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE reconstruction.provider_jobs
		SET error_message = $2, updated_at = now()
		WHERE id = $1 AND status IN ('queued','uploading','processing')
	`, rowID, pollingErr.Error())
	return err
}

func (r *PostgresReconstructionRepository) markReconstructionFailed(ctx context.Context, target pendingProviderJob, providerStatus, reason string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		UPDATE reconstruction.provider_jobs
		SET status = $2, error_message = $3, updated_at = now()
		WHERE id = $1
	`, target.ID, providerStatus, reason); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tour.tour_jobs
		SET status = 'quality_failed', failure_reason = $2, completed_at = now(), updated_at = now()
		WHERE id = $1
	`, target.TourJobID, reason); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tour.tours
		SET status = 'quality_failed', updated_at = now()
		WHERE property_id = (SELECT property_id FROM tour.tour_jobs WHERE id = $1)
	`, target.TourJobID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	r.publish(ctx, events.ReconstructionFailedV1, map[string]any{
		"tour_job_id": target.TourJobID, "provider_job_id": target.ProviderJobID, "reason": reason,
	})
	return nil
}

func (r *PostgresReconstructionRepository) findPaidTourJob(ctx context.Context, orderID string) (*TourJobForReconstruction, error) {
	item := &TourJobForReconstruction{}
	err := r.db.QueryRowContext(ctx, `
		SELECT j.id::text, j.property_id::text, j.video_media_asset_id::text, coalesce(m.storage_path,''), o.purpose
		FROM tour.tour_jobs j
		JOIN payment.payment_orders o ON o.id = j.payment_order_id
		LEFT JOIN media.media_assets m ON m.id = j.video_media_asset_id
		WHERE o.id = $1 AND o.status = 'payment_success'
	`, orderID).Scan(&item.TourJobID, &item.PropertyID, &item.VideoMediaAssetID, &item.VideoStoragePath, &item.Purpose)
	return item, err
}

func (r *PostgresReconstructionRepository) saveCompletedReconstruction(ctx context.Context, job *TourJobForReconstruction, reconstructionJob *provider.ReconstructionJob, assets *provider.ReconstructionAssets) error {
	requestPayload, _ := json.Marshal(map[string]any{"video_media_asset_id": job.VideoMediaAssetID})
	responsePayload, _ := json.Marshal(assets)
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		UPDATE tour.tour_jobs
		SET status = 'quality_checking', started_at = coalesce(started_at, now()), updated_at = now()
		WHERE id = $1
	`, job.TourJobID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO reconstruction.provider_jobs (
			id, tour_job_id, provider_name, provider_job_id, status, request_payload, response_payload, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6::jsonb,$7::jsonb,now(),now())
		ON CONFLICT (provider_name, provider_job_id) DO UPDATE
		SET status = EXCLUDED.status,
			response_payload = EXCLUDED.response_payload,
			updated_at = now()
	`, uuid.NewString(), job.TourJobID, reconstructionJob.ProviderName, reconstructionJob.ProviderJobID, reconstructionJob.Status, string(requestPayload), string(responsePayload)); err != nil {
		return fmt.Errorf("insert reconstruction provider job: %w", err)
	}

	var tourID, slug string
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO tour.tours (id, property_id, slug, status, public_asset_base_url, created_at, updated_at)
		VALUES ($1,$2,$3,'quality_checking',NULL,now(),now())
		ON CONFLICT (property_id) DO UPDATE
		SET status = 'quality_checking',
			public_asset_base_url = NULL,
			updated_at = now()
		RETURNING id::text, slug
	`, uuid.NewString(), job.PropertyID, "tour-"+strings.ReplaceAll(job.PropertyID, "-", "")).
		Scan(&tourID, &slug); err != nil {
		return fmt.Errorf("upsert tour shell: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tour.tour_assets WHERE tour_id = $1`, tourID); err != nil {
		return err
	}
	for _, asset := range assets.Assets {
		fileName := assetFileName(asset)
		storagePath := "quarantine/tours/" + slug + "/provider/" + reconstructionJob.ProviderJobID + "/" + fileName
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO tour.tour_assets (id, tour_id, asset_type, storage_bucket, storage_path, public_url, format, size_bytes, created_at)
			VALUES ($1,$2,$3,'realestate-quarantine',$4,NULL,$5,$6,now())
		`, uuid.NewString(), tourID, asset.Type, storagePath, asset.Format, asset.SizeBytes); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *PostgresReconstructionRepository) GetProviderJob(ctx context.Context, providerJobID string) (*ProviderJob, error) {
	item := &ProviderJob{}
	err := r.db.QueryRowContext(ctx, `
		SELECT p.id::text, p.tour_job_id::text, p.provider_name, p.provider_job_id, p.status,
			coalesce(p.error_message,''), j.status, coalesce(j.quality_score,0)::float8,
			coalesce(j.failure_reason,''), p.created_at, p.updated_at
		FROM reconstruction.provider_jobs p
		JOIN tour.tour_jobs j ON j.id = p.tour_job_id
		WHERE p.provider_job_id = $1
	`, providerJobID).Scan(
		&item.ID, &item.TourJobID, &item.ProviderName, &item.ProviderJobID, &item.Status,
		&item.ErrorMessage, &item.TourStatus, &item.QualityScore, &item.FailureReason,
		&item.CreatedAt, &item.UpdatedAt,
	)
	return item, err
}

// PromoteValidatedAssets moves only renderer-checked artifacts into the public
// asset set. Provider archives and unreviewed splats remain quarantined.
func (r *PostgresReconstructionRepository) PromoteValidatedAssets(ctx context.Context, providerJobID string, input AssetPromotion) error {
	if len(input.Assets) == 0 {
		return fmt.Errorf("at least one validated asset is required")
	}
	for _, asset := range input.Assets {
		if !allowedValidatedAssetType(asset.Type) {
			return fmt.Errorf("asset type %q cannot be promoted", asset.Type)
		}
		if asset.StoragePath == "" || strings.Contains(asset.StoragePath, "..") {
			return fmt.Errorf("asset %q has an invalid storage path", asset.Type)
		}
		if asset.PublicURL == "" {
			return fmt.Errorf("asset %q requires a public URL", asset.Type)
		}
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var tourID, providerStatus, tourStatus string
	if err := tx.QueryRowContext(ctx, `
		SELECT t.id::text, p.status, t.status
		FROM reconstruction.provider_jobs p
		JOIN tour.tour_jobs j ON j.id = p.tour_job_id
		JOIN tour.tours t ON t.property_id = j.property_id
		WHERE p.provider_job_id = $1
		FOR UPDATE OF p, t
	`, providerJobID).Scan(&tourID, &providerStatus, &tourStatus); err != nil {
		return err
	}
	if providerStatus != "completed" || (tourStatus != "quality_checking" && tourStatus != "ready_for_review") {
		return fmt.Errorf("reconstruction is not ready for validated assets")
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM tour.tour_assets
		WHERE tour_id = $1 AND storage_bucket = 'realestate-public'
	`, tourID); err != nil {
		return err
	}
	for _, asset := range input.Assets {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO tour.tour_assets (
				id, tour_id, asset_type, storage_bucket, storage_path, public_url, format, size_bytes, created_at
			) VALUES ($1,$2,$3,'realestate-public',$4,$5,$6,$7,now())
		`, uuid.NewString(), tourID, asset.Type, asset.StoragePath, asset.PublicURL, asset.Format, asset.SizeBytes); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tour.tours
		SET public_asset_base_url = $2, updated_at = now()
		WHERE id = $1
	`, tourID, input.PublicAssetBaseURL); err != nil {
		return err
	}
	return tx.Commit()
}

// ReviewQuality is the final server-side publish gate. A provider success is
// insufficient: passing also requires a validated splat and walk-collision.
func (r *PostgresReconstructionRepository) ReviewQuality(ctx context.Context, providerJobID string, review QualityReview) error {
	if err := review.ValidateForPublication(); err != nil {
		return err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var tourJobID, tourID, providerStatus, tourStatus string
	if err := tx.QueryRowContext(ctx, `
		SELECT j.id::text, t.id::text, p.status, t.status
		FROM reconstruction.provider_jobs p
		JOIN tour.tour_jobs j ON j.id = p.tour_job_id
		JOIN tour.tours t ON t.property_id = j.property_id
		WHERE p.provider_job_id = $1
		FOR UPDATE OF p, j, t
	`, providerJobID).Scan(&tourJobID, &tourID, &providerStatus, &tourStatus); err != nil {
		return err
	}
	if providerStatus != "completed" || tourStatus != "quality_checking" {
		return fmt.Errorf("reconstruction is not awaiting quality review")
	}
	reason := strings.TrimSpace(strings.Join(review.Reasons, " "))
	if !review.Passed {
		if reason == "" {
			reason = "reconstruction failed visual quality review"
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE tour.tour_jobs
			SET status = 'quality_failed', quality_score = $2, failure_reason = $3, completed_at = now(), updated_at = now()
			WHERE id = $1
		`, tourJobID, review.Score, reason); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE tour.tours SET status = 'quality_failed', updated_at = now() WHERE id = $1
		`, tourID); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		r.publish(ctx, events.ReconstructionFailedV1, map[string]any{
			"tour_job_id": tourJobID, "provider_job_id": providerJobID, "reason": reason,
		})
		return nil
	}
	var requiredAssetCount int
	if err := tx.QueryRowContext(ctx, `
		SELECT count(DISTINCT asset_type)
		FROM tour.tour_assets
		WHERE tour_id = $1
			AND public_url IS NOT NULL
			AND asset_type IN ('gaussian_splat','walk_collision')
	`, tourID).Scan(&requiredAssetCount); err != nil {
		return err
	}
	if requiredAssetCount != 2 {
		return fmt.Errorf("validated gaussian_splat and walk_collision assets are required before approval")
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tour.tour_jobs
		SET status = 'ready_for_review', quality_score = $2, failure_reason = NULL, completed_at = now(), updated_at = now()
		WHERE id = $1
	`, tourJobID, review.Score); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tour.tours SET status = 'ready_for_review', updated_at = now() WHERE id = $1
	`, tourID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	r.publish(ctx, events.TourReadyForReviewV1, map[string]any{
		"tour_job_id": tourJobID, "provider_job_id": providerJobID, "quality_score": review.Score,
	})
	return nil
}

func allowedValidatedAssetType(assetType string) bool {
	switch assetType {
	case "gaussian_splat", "walk_collision", "thumbnail", "manifest":
		return true
	default:
		return false
	}
}

type pendingProviderJob struct {
	ID            string
	TourJobID     string
	ProviderName  string
	ProviderJobID string
	Status        string
}

func (r *PostgresReconstructionRepository) publish(ctx context.Context, eventType string, payload map[string]any) {
	if r.outbox == nil {
		return
	}
	_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), eventType, "reconstruction-service", payload))
}

func assetFileName(asset provider.ReconstructionAsset) string {
	base := path.Base(strings.ReplaceAll(asset.SourceURL, "\\", "/"))
	if base == "." || base == "/" || base == "" {
		switch asset.Type {
		case "gaussian_splat":
			return "model.splat"
		case "thumbnail":
			return "preview.jpg"
		default:
			return asset.Type + "." + asset.Format
		}
	}
	return base
}
