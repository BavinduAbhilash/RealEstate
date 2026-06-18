package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/google/uuid"
)

type EventOutbox interface {
	Add(ctx context.Context, envelope events.Envelope) error
}

type PostgresMediaRepository struct {
	db     *sql.DB
	outbox EventOutbox
}

func NewPostgresMediaRepository(db *sql.DB, outbox EventOutbox) *PostgresMediaRepository {
	return &PostgresMediaRepository{db: db, outbox: outbox}
}

func (r *PostgresMediaRepository) CreateUploadSession(ctx context.Context, input UploadSessionInput) (*UploadSession, error) {
	if input.UserID == "" || input.MediaType == "" || input.Purpose == "" {
		return nil, errors.New("user_id, media_type and purpose are required")
	}
	now := time.Now().UTC()
	expires := now.Add(30 * time.Minute)
	session := &UploadSession{}
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO media.upload_sessions (
			id, user_id, property_id, media_type, purpose, storage_path, upload_status, expires_at, created_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,'created',$7,$8)
		RETURNING id, user_id, coalesce(property_id::text,''), media_type, purpose, storage_path, upload_status, expires_at, created_at
	`, uuid.NewString(), input.UserID, nullableString(input.PropertyID), input.MediaType, input.Purpose,
		"private/"+input.UserID+"/uploads/"+uuid.NewString(), expires, now).Scan(
		&session.ID, &session.UserID, &session.PropertyID, &session.MediaType, &session.Purpose,
		&session.StoragePath, &session.UploadStatus, &session.ExpiresAt, &session.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create upload session: %w", err)
	}
	return session, nil
}

func (r *PostgresMediaRepository) CreateMediaAsset(ctx context.Context, input MediaAssetInput) (*MediaAsset, error) {
	if input.OwnerUserID == "" || input.MediaType == "" || input.Purpose == "" {
		return nil, errors.New("owner_user_id, media_type and purpose are required")
	}
	if err := validateMediaType(input.MediaType, input.ContentType, input.SizeBytes); err != nil {
		return nil, err
	}
	if input.ID == "" {
		input.ID = uuid.NewString()
	}
	visibility := input.Visibility
	if visibility == "" {
		visibility = "private"
	}
	bucket := input.StorageBucket
	if bucket == "" {
		bucket = "realestate-private"
		if visibility == "public" {
			bucket = "realestate-public"
		}
	}
	path := input.StoragePath
	if path == "" {
		path = visibility + "/" + input.OwnerUserID + "/" + uuid.NewString()
	}
	now := time.Now().UTC()
	asset := &MediaAsset{}
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO media.media_assets (
			id, owner_user_id, property_id, media_type, purpose, storage_bucket, storage_path,
			public_url, content_type, size_bytes, checksum, status, visibility, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'uploaded',$12,$13,$13)
		RETURNING id, owner_user_id, coalesce(property_id::text,''), media_type, purpose, storage_bucket, storage_path,
			coalesce(public_url,''), coalesce(content_type,''), coalesce(size_bytes,0), coalesce(checksum,''), status, visibility, created_at, updated_at
	`, input.ID, input.OwnerUserID, nullableString(input.PropertyID), input.MediaType, input.Purpose,
		bucket, path, nullableString(input.PublicURL), input.ContentType, input.SizeBytes, input.Checksum, visibility, now).Scan(
		&asset.ID, &asset.OwnerUserID, &asset.PropertyID, &asset.MediaType, &asset.Purpose, &asset.StorageBucket,
		&asset.StoragePath, &asset.PublicURL, &asset.ContentType, &asset.SizeBytes, &asset.Checksum, &asset.Status,
		&asset.Visibility, &asset.CreatedAt, &asset.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create media asset: %w", err)
	}
	if asset.MediaType == "video" && r.outbox != nil {
		_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), events.MediaVideoUploadedV1, "media-service", map[string]any{
			"media_asset_id": asset.ID,
			"property_id":    asset.PropertyID,
		}))
	}
	return asset, nil
}

func (r *PostgresMediaRepository) GetOwnerMediaAsset(ctx context.Context, ownerUserID string, mediaAssetID string) (*MediaAsset, error) {
	asset := &MediaAsset{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, owner_user_id, coalesce(property_id::text,''), media_type, purpose, storage_bucket, storage_path,
			coalesce(public_url,''), coalesce(content_type,''), coalesce(size_bytes,0), coalesce(checksum,''), status, visibility, created_at, updated_at
		FROM media.media_assets
		WHERE id = $1 AND owner_user_id = $2
	`, mediaAssetID, ownerUserID).Scan(
		&asset.ID, &asset.OwnerUserID, &asset.PropertyID, &asset.MediaType, &asset.Purpose, &asset.StorageBucket,
		&asset.StoragePath, &asset.PublicURL, &asset.ContentType, &asset.SizeBytes, &asset.Checksum, &asset.Status,
		&asset.Visibility, &asset.CreatedAt, &asset.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return asset, nil
}

func (r *PostgresMediaRepository) DeleteOwnerMediaAsset(ctx context.Context, ownerUserID string, mediaAssetID string) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE media.media_assets
		SET status = 'deleted', updated_at = now()
		WHERE id = $1 AND owner_user_id = $2 AND visibility = 'private'
	`, mediaAssetID, ownerUserID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return sql.ErrNoRows
	}
	return err
}

func validateMediaType(mediaType string, contentType string, sizeBytes int64) error {
	if sizeBytes < 0 {
		return errors.New("size_bytes cannot be negative")
	}
	if mediaType == "video" && contentType != "" && !strings.HasPrefix(contentType, "video/") {
		return errors.New("video media requires video content type")
	}
	if mediaType == "photo" && contentType != "" && !strings.HasPrefix(contentType, "image/") {
		return errors.New("photo media requires image content type")
	}
	if mediaType == "document" && contentType != "" && !(strings.HasPrefix(contentType, "application/") || strings.HasPrefix(contentType, "image/")) {
		return errors.New("document media requires document or image content type")
	}
	return nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
