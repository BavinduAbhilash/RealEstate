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
	db       *sql.DB
	outbox   EventOutbox
	provider provider.ReconstructionProvider
}

func NewPostgresReconstructionRepository(db *sql.DB, outbox EventOutbox, provider provider.ReconstructionProvider) *PostgresReconstructionRepository {
	return &PostgresReconstructionRepository{db: db, outbox: outbox, provider: provider}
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
	assets, err := r.provider.GetAssets(ctx, reconstructionJob.ProviderJobID)
	if err != nil {
		return err
	}
	if err := r.saveCompletedReconstruction(ctx, job, reconstructionJob, assets); err != nil {
		return err
	}
	r.publish(ctx, events.ReconstructionJobCreatedV1, map[string]any{"tour_job_id": job.TourJobID, "provider_job_id": reconstructionJob.ProviderJobID})
	r.publish(ctx, events.ReconstructionCompletedV1, map[string]any{"tour_job_id": job.TourJobID, "provider_job_id": reconstructionJob.ProviderJobID})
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
		SET status = 'generating_manifest', started_at = coalesce(started_at, now()), updated_at = now()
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
		VALUES ($1,$2,$3,'generating_manifest',$4,now(),now())
		ON CONFLICT (property_id) DO UPDATE
		SET status = 'generating_manifest',
			public_asset_base_url = EXCLUDED.public_asset_base_url,
			updated_at = now()
		RETURNING id::text, slug
	`, uuid.NewString(), job.PropertyID, "tour-"+strings.ReplaceAll(job.PropertyID, "-", ""), "https://cdn.example.com/public/tours/"+job.PropertyID).
		Scan(&tourID, &slug); err != nil {
		return fmt.Errorf("upsert tour shell: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tour.tour_assets WHERE tour_id = $1`, tourID); err != nil {
		return err
	}
	for _, asset := range assets.Assets {
		fileName := assetFileName(asset)
		storagePath := "public/tours/" + slug + "/assets/" + fileName
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO tour.tour_assets (id, tour_id, asset_type, storage_bucket, storage_path, public_url, format, size_bytes, created_at)
			VALUES ($1,$2,$3,'realestate-public',$4,$5,$6,$7,now())
		`, uuid.NewString(), tourID, asset.Type, storagePath, "https://cdn.example.com/"+storagePath, asset.Format, asset.SizeBytes); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *PostgresReconstructionRepository) publish(ctx context.Context, eventType string, payload map[string]any) {
	if r.outbox == nil {
		return
	}
	_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), eventType, "reconstruction-service", payload))
}

func assetFileName(asset provider.ReconstructionAsset) string {
	base := path.Base(asset.SourceURL)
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
