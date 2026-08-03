package verificationdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/google/uuid"
)

type EventOutbox interface {
	Add(ctx context.Context, envelope events.Envelope) error
}

type PostgresVerificationRepository struct {
	db     *sql.DB
	outbox EventOutbox
}

func NewPostgresVerificationRepository(db *sql.DB, outbox EventOutbox) *PostgresVerificationRepository {
	return &PostgresVerificationRepository{db: db, outbox: outbox}
}

func (r *PostgresVerificationRepository) SubmitIdentity(ctx context.Context, input IdentityVerificationInput) (*OwnerVerification, error) {
	if input.UserID == "" || input.VerificationType == "" {
		return nil, errors.New("user_id and verification_type are required")
	}
	now := time.Now().UTC()
	item := &OwnerVerification{}
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO verification.owner_verifications (
			id, user_id, status, verification_type, submitted_at, created_at, updated_at
		)
		VALUES ($1,$2,'pending',$3,$4,$4,$4)
		RETURNING id, user_id, status, verification_type, submitted_at, coalesce(reviewed_by::text,''), reviewed_at, coalesce(rejection_reason,''), created_at, updated_at
	`, uuid.NewString(), input.UserID, input.VerificationType, now).Scan(
		&item.ID, &item.UserID, &item.Status, &item.VerificationType, &item.SubmittedAt,
		&item.ReviewedBy, &item.ReviewedAt, &item.RejectionReason, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("submit identity verification: %w", err)
	}
	if r.outbox != nil {
		_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), events.VerificationSubmittedV1, "verification-service", map[string]any{
			"verification_id": item.ID,
			"user_id":         item.UserID,
		}))
	}
	return item, nil
}

func (r *PostgresVerificationRepository) OwnerStatus(ctx context.Context, userID string) ([]OwnerVerification, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, status, verification_type, submitted_at, coalesce(reviewed_by::text,''), reviewed_at, coalesce(rejection_reason,''), created_at, updated_at
		FROM verification.owner_verifications
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []OwnerVerification{}
	for rows.Next() {
		var item OwnerVerification
		if err := rows.Scan(&item.ID, &item.UserID, &item.Status, &item.VerificationType, &item.SubmittedAt,
			&item.ReviewedBy, &item.ReviewedAt, &item.RejectionReason, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresVerificationRepository) SubmitPropertyDocument(ctx context.Context, input PropertyDocumentInput) (*PropertyDocument, error) {
	if input.OwnerUserID == "" || input.PropertyID == "" || input.DocumentType == "" || input.MediaAssetID == "" {
		return nil, errors.New("owner_user_id, property_id, document_type and media_asset_id are required")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var valid bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM listing.properties p
			JOIN media.media_assets m ON m.property_id = p.id
			WHERE p.id = $1
				AND p.owner_user_id = $2
				AND m.id = $3
				AND m.owner_user_id = $2
				AND m.visibility = 'private'
		)
	`, input.PropertyID, input.OwnerUserID, input.MediaAssetID).Scan(&valid); err != nil {
		return nil, fmt.Errorf("validate property document ownership: %w", err)
	}
	if !valid {
		return nil, sql.ErrNoRows
	}
	now := time.Now().UTC()
	doc := &PropertyDocument{}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO verification.property_documents (
			id, property_id, owner_user_id, document_type, media_asset_id, status, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,'pending',$6,$6)
		RETURNING id, property_id, owner_user_id, document_type, media_asset_id, status, coalesce(reviewed_by::text,''), reviewed_at, coalesce(rejection_reason,''), created_at, updated_at
	`, uuid.NewString(), input.PropertyID, input.OwnerUserID, input.DocumentType, input.MediaAssetID, now).Scan(
		&doc.ID, &doc.PropertyID, &doc.OwnerUserID, &doc.DocumentType, &doc.MediaAssetID, &doc.Status,
		&doc.ReviewedBy, &doc.ReviewedAt, &doc.RejectionReason, &doc.CreatedAt, &doc.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("submit property document: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO verification.property_trust_scores (property_id, documents_uploaded, score, updated_at)
		VALUES ($1,true,15,$2)
		ON CONFLICT (property_id) DO UPDATE
		SET documents_uploaded = true,
			score = verification.property_trust_scores.score + CASE WHEN verification.property_trust_scores.documents_uploaded THEN 0 ELSE 15 END,
			updated_at = $2
	`, input.PropertyID, now); err != nil {
		return nil, fmt.Errorf("update trust score documents flag: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return doc, nil
}

func (r *PostgresVerificationRepository) OwnerPropertyDocuments(ctx context.Context, ownerUserID string, propertyID string) ([]PropertyDocument, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, property_id, owner_user_id, document_type, media_asset_id, status, coalesce(reviewed_by::text,''), reviewed_at, coalesce(rejection_reason,''), created_at, updated_at
		FROM verification.property_documents
		WHERE owner_user_id = $1 AND property_id = $2
		ORDER BY created_at DESC
	`, ownerUserID, propertyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDocuments(rows)
}

func (r *PostgresVerificationRepository) PublicTrustScore(ctx context.Context, propertyID string) (*TrustScore, error) {
	score := &TrustScore{}
	err := r.db.QueryRowContext(ctx, `
		SELECT property_id, phone_verified, email_verified, owner_identity_verified, documents_uploaded,
			location_verified, ai_tour_available, lawyer_reviewed, score, updated_at
		FROM verification.property_trust_scores
		WHERE property_id = $1
	`, propertyID).Scan(&score.PropertyID, &score.PhoneVerified, &score.EmailVerified, &score.OwnerIdentityVerified,
		&score.DocumentsUploaded, &score.LocationVerified, &score.AITourAvailable, &score.LawyerReviewed,
		&score.Score, &score.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return score, nil
}

func (r *PostgresVerificationRepository) ReviewQueue(ctx context.Context) (*ReviewQueue, error) {
	ownerRows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, status, verification_type, submitted_at, coalesce(reviewed_by::text,''), reviewed_at, coalesce(rejection_reason,''), created_at, updated_at
		FROM verification.owner_verifications
		WHERE status = 'pending'
		ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer ownerRows.Close()
	owners := []OwnerVerification{}
	for ownerRows.Next() {
		var item OwnerVerification
		if err := ownerRows.Scan(&item.ID, &item.UserID, &item.Status, &item.VerificationType, &item.SubmittedAt,
			&item.ReviewedBy, &item.ReviewedAt, &item.RejectionReason, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		owners = append(owners, item)
	}
	if err := ownerRows.Err(); err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, property_id, owner_user_id, document_type, media_asset_id, status, coalesce(reviewed_by::text,''), reviewed_at, coalesce(rejection_reason,''), created_at, updated_at
		FROM verification.property_documents
		WHERE status = 'pending'
		ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	docs, err := scanDocuments(rows)
	if err != nil {
		return nil, err
	}
	return &ReviewQueue{OwnerVerifications: owners, PropertyDocuments: docs}, nil
}

func (r *PostgresVerificationRepository) AdminReview(ctx context.Context, adminUserID string, entityID string, approved bool, reason string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	status := "rejected"
	eventType := "verification.rejected.v1"
	var propertyID string
	ownerApproved := false
	documentApproved := false
	if approved {
		status = "approved"
		eventType = "verification.approved.v1"
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE verification.owner_verifications
		SET status = $2, reviewed_by = $3, reviewed_at = now(), rejection_reason = $4, updated_at = now()
		WHERE id = $1
	`, entityID, status, adminUserID, nullableString(reason))
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected > 0 && approved {
		ownerApproved = true
	}
	if affected == 0 {
		err = tx.QueryRowContext(ctx, `
			UPDATE verification.property_documents
			SET status = $2, reviewed_by = $3, reviewed_at = now(), rejection_reason = $4, updated_at = now()
			WHERE id = $1
			RETURNING property_id::text
		`, entityID, status, adminUserID, nullableString(reason)).Scan(&propertyID)
		if errors.Is(err, sql.ErrNoRows) {
			affected = 0
		} else if err != nil {
			return err
		} else {
			affected = 1
			documentApproved = approved
		}
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	if ownerApproved {
		if err := r.markOwnerIdentityVerified(ctx, tx, entityID); err != nil {
			return err
		}
	}
	if documentApproved {
		if err := r.markPropertyDocumentApproved(ctx, tx, propertyID); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if r.outbox != nil {
		_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), events.NotificationRequestedV1, "verification-service", map[string]any{
			"template_key": eventType,
			"entity_id":    entityID,
		}))
	}
	return nil
}

func (r *PostgresVerificationRepository) markOwnerIdentityVerified(ctx context.Context, tx *sql.Tx, verificationID string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO verification.property_trust_scores (property_id, owner_identity_verified, score, updated_at)
		SELECT p.id, true, 20, now()
		FROM listing.properties p
		JOIN verification.owner_verifications v ON v.user_id = p.owner_user_id
		WHERE v.id = $1
		ON CONFLICT (property_id) DO UPDATE
		SET owner_identity_verified = true,
			score = verification.property_trust_scores.score + CASE WHEN verification.property_trust_scores.owner_identity_verified THEN 0 ELSE 20 END,
			updated_at = now()
	`, verificationID)
	if err != nil {
		return fmt.Errorf("update owner identity trust scores: %w", err)
	}
	return nil
}

func (r *PostgresVerificationRepository) markPropertyDocumentApproved(ctx context.Context, tx *sql.Tx, propertyID string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE verification.property_trust_scores
		SET documents_uploaded = true,
			score = CASE WHEN documents_uploaded THEN score ELSE score + 15 END,
			lawyer_reviewed = CASE WHEN EXISTS (
				SELECT 1
				FROM verification.property_documents
				WHERE property_id = $1
					AND status = 'approved'
					AND document_type = 'lawyer_review_document'
			) THEN true ELSE lawyer_reviewed END,
			updated_at = now()
		WHERE property_id = $1
	`, propertyID)
	if err != nil {
		return fmt.Errorf("update property document trust score: %w", err)
	}
	return nil
}

func scanDocuments(rows *sql.Rows) ([]PropertyDocument, error) {
	docs := []PropertyDocument{}
	for rows.Next() {
		var doc PropertyDocument
		if err := rows.Scan(&doc.ID, &doc.PropertyID, &doc.OwnerUserID, &doc.DocumentType, &doc.MediaAssetID,
			&doc.Status, &doc.ReviewedBy, &doc.ReviewedAt, &doc.RejectionReason, &doc.CreatedAt, &doc.UpdatedAt); err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	return docs, rows.Err()
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
