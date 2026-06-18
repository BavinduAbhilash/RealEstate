package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/google/uuid"
)

type EventOutbox interface {
	Add(ctx context.Context, envelope events.Envelope) error
}

type PostgresAdminRepository struct {
	db     *sql.DB
	outbox EventOutbox
}

func NewPostgresAdminRepository(db *sql.DB, outbox EventOutbox) *PostgresAdminRepository {
	return &PostgresAdminRepository{db: db, outbox: outbox}
}

func (r *PostgresAdminRepository) ListListings(ctx context.Context) ([]Listing, error) {
	rows, err := r.db.QueryContext(ctx, listingSelectSQL()+`
		ORDER BY p.created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list admin listings: %w", err)
	}
	defer rows.Close()

	items := []Listing{}
	for rows.Next() {
		item, err := scanListing(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *PostgresAdminRepository) GetListing(ctx context.Context, id string) (*Listing, error) {
	return scanListing(r.db.QueryRowContext(ctx, listingSelectSQL()+`
		WHERE p.id = $1
	`, id))
}

func (r *PostgresAdminRepository) ReviewListing(ctx context.Context, input ReviewInput) (*Listing, error) {
	status := "rejected"
	action := "listing.reject"
	template := "listing.rejected.v1"
	if input.Approved {
		status = "approved"
		action = "listing.approve"
		template = "listing.approved.v1"
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	listing, err := scanListing(tx.QueryRowContext(ctx, `
		UPDATE listing.properties p
		SET status = $2, updated_at = now()
		WHERE p.id = $1
		RETURNING p.id::text, p.owner_user_id::text, p.slug, p.title, coalesce(p.description,''), p.property_type,
			p.sale_or_rent, p.status, coalesce(p.price_lkr,0)::text, p.ai_tour_available, p.created_at,
			p.updated_at, p.published_at
	`, input.EntityID, status))
	if err != nil {
		return nil, err
	}
	if err := r.insertAdminReview(ctx, tx, input.Actor.AdminUserID, "property", listing.ID, status, input.Reason); err != nil {
		return nil, err
	}
	if err := r.insertAudit(ctx, tx, input.Actor, action, "property", listing.ID, map[string]any{"reason": input.Reason}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	r.publish(ctx, events.NotificationRequestedV1, map[string]any{"template_key": template, "user_id": listing.OwnerUserID, "entity_id": listing.ID})
	r.publish(ctx, events.AdminReviewCompletedV1, map[string]any{"entity_type": "property", "entity_id": listing.ID, "status": status})
	return listing, nil
}

func (r *PostgresAdminRepository) ListVerification(ctx context.Context) (*VerificationQueue, error) {
	ownerRows, err := r.db.QueryContext(ctx, `
		SELECT id::text, user_id::text, status, verification_type, submitted_at, coalesce(reviewed_by::text,''),
			reviewed_at, coalesce(rejection_reason,''), created_at, updated_at
		FROM verification.owner_verifications
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list owner verifications: %w", err)
	}
	defer ownerRows.Close()

	owners := []OwnerVerification{}
	for ownerRows.Next() {
		item, err := scanOwnerVerification(ownerRows)
		if err != nil {
			return nil, err
		}
		owners = append(owners, *item)
	}
	if err := ownerRows.Err(); err != nil {
		return nil, err
	}

	docRows, err := r.db.QueryContext(ctx, `
		SELECT id::text, property_id::text, owner_user_id::text, document_type, media_asset_id::text, status,
			coalesce(reviewed_by::text,''), reviewed_at, coalesce(rejection_reason,''), created_at, updated_at
		FROM verification.property_documents
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list property documents: %w", err)
	}
	defer docRows.Close()

	docs := []PropertyDocument{}
	for docRows.Next() {
		item, err := scanPropertyDocument(docRows)
		if err != nil {
			return nil, err
		}
		docs = append(docs, *item)
	}
	if err := docRows.Err(); err != nil {
		return nil, err
	}
	return &VerificationQueue{OwnerVerifications: owners, PropertyDocuments: docs}, nil
}

func (r *PostgresAdminRepository) ReviewVerification(ctx context.Context, input ReviewInput) (*ReviewResult, error) {
	status := "rejected"
	action := "verification.reject"
	template := "verification.rejected.v1"
	if input.Approved {
		status = "approved"
		action = "verification.approve"
		template = "verification.approved.v1"
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var userID string
	result := &ReviewResult{EntityID: input.EntityID, Status: status}
	err = tx.QueryRowContext(ctx, `
		UPDATE verification.owner_verifications
		SET status = $2, reviewed_by = $3, reviewed_at = now(), rejection_reason = $4, updated_at = now()
		WHERE id = $1
		RETURNING user_id::text
	`, input.EntityID, status, input.Actor.AdminUserID, nullableString(input.Reason)).Scan(&userID)
	if err == nil {
		result.EntityType = "owner_verification"
		if input.Approved {
			if err := markOwnerIdentityVerified(ctx, tx, input.EntityID); err != nil {
				return nil, err
			}
		}
	} else if errors.Is(err, sql.ErrNoRows) {
		var propertyID, documentType string
		err = tx.QueryRowContext(ctx, `
			UPDATE verification.property_documents
			SET status = $2, reviewed_by = $3, reviewed_at = now(), rejection_reason = $4, updated_at = now()
			WHERE id = $1
			RETURNING property_id::text, owner_user_id::text, document_type
		`, input.EntityID, status, input.Actor.AdminUserID, nullableString(input.Reason)).Scan(&propertyID, &userID, &documentType)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		if err != nil {
			return nil, err
		}
		result.EntityType = "property_document"
		if input.Approved {
			if err := markPropertyDocumentApproved(ctx, tx, propertyID, documentType == "lawyer_review_document"); err != nil {
				return nil, err
			}
		}
	} else if err != nil {
		return nil, err
	}

	if err := r.insertAdminReview(ctx, tx, input.Actor.AdminUserID, result.EntityType, result.EntityID, status, input.Reason); err != nil {
		return nil, err
	}
	if err := r.insertAudit(ctx, tx, input.Actor, action, result.EntityType, result.EntityID, map[string]any{"reason": input.Reason}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	r.publish(ctx, events.NotificationRequestedV1, map[string]any{"template_key": template, "user_id": userID, "entity_id": result.EntityID})
	r.publish(ctx, events.AdminReviewCompletedV1, map[string]any{"entity_type": result.EntityType, "entity_id": result.EntityID, "status": status})
	return result, nil
}

func (r *PostgresAdminRepository) ListTourJobs(ctx context.Context) ([]TourJob, error) {
	rows, err := r.db.QueryContext(ctx, tourJobSelectSQL()+` ORDER BY j.created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list tour jobs: %w", err)
	}
	defer rows.Close()
	items := []TourJob{}
	for rows.Next() {
		item, err := scanTourJob(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *PostgresAdminRepository) GetTourJob(ctx context.Context, id string) (*TourJob, error) {
	return scanTourJob(r.db.QueryRowContext(ctx, tourJobSelectSQL()+` WHERE j.id = $1`, id))
}

func (r *PostgresAdminRepository) UpdateTourJobStatus(ctx context.Context, input TourJobActionInput) (*TourJob, error) {
	status := "quality_checking"
	action := "tour_job.retry"
	if input.Action == "cancel" {
		status = "cancelled"
		action = "tour_job.cancel"
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	job, err := scanTourJob(tx.QueryRowContext(ctx, `
		UPDATE tour.tour_jobs j
		SET status = $2, updated_at = now()
		WHERE j.id = $1
		RETURNING j.id::text, j.property_id::text, j.video_media_asset_id::text, j.status, coalesce(j.quality_score,0)::text,
			coalesce(j.failure_reason,''), coalesce(j.payment_order_id::text,''), j.created_by::text, j.created_at,
			j.updated_at, j.started_at, j.completed_at
	`, input.JobID, status))
	if err != nil {
		return nil, err
	}
	if err := r.insertAudit(ctx, tx, input.Actor, action, "tour_job", job.ID, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return job, nil
}

func (r *PostgresAdminRepository) ListPayments(ctx context.Context) ([]PaymentOrder, error) {
	rows, err := r.db.QueryContext(ctx, paymentSelectSQL()+` ORDER BY o.created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	defer rows.Close()
	items := []PaymentOrder{}
	for rows.Next() {
		item, err := scanPaymentOrder(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *PostgresAdminRepository) RefundPayment(ctx context.Context, input RefundInput) (*Refund, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	order, err := scanPaymentOrder(tx.QueryRowContext(ctx, paymentSelectSQL()+` WHERE o.id = $1 FOR UPDATE`, input.PaymentOrderID))
	if err != nil {
		return nil, err
	}
	amount := input.Amount
	if amount <= 0 {
		amount = order.Amount
	}
	now := time.Now().UTC()
	refund := &Refund{
		ID:             uuid.NewString(),
		PaymentOrderID: order.ID,
		Amount:         amount,
		Currency:       order.Currency,
		Reason:         input.Reason,
		Status:         "refunded",
		CreatedBy:      input.Actor.AdminUserID,
		CreatedAt:      now,
		ProcessedAt:    &now,
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO payment.refunds (id, payment_order_id, amount, currency, reason, status, created_by, created_at, processed_at)
		VALUES ($1,$2,$3,$4,$5,'refunded',$6,$7,$7)
	`, refund.ID, refund.PaymentOrderID, refund.Amount, refund.Currency, nullableString(refund.Reason), refund.CreatedBy, now); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE payment.payment_orders SET status = 'refunded', updated_at = now() WHERE id = $1`, order.ID); err != nil {
		return nil, err
	}
	if err := r.insertAudit(ctx, tx, input.Actor, "payment.refund", "payment_order", order.ID, map[string]any{"refund_id": refund.ID, "reason": input.Reason}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return refund, nil
}

func (r *PostgresAdminRepository) CreditOwner(ctx context.Context, input CreditInput) (*SellerCredit, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	order, err := scanPaymentOrder(tx.QueryRowContext(ctx, paymentSelectSQL()+` WHERE o.id = $1 FOR UPDATE`, input.PaymentOrderID))
	if err != nil {
		return nil, err
	}
	amount := input.Amount
	if amount <= 0 {
		amount = order.Amount
	}
	credit := &SellerCredit{
		ID:        uuid.NewString(),
		UserID:    order.UserID,
		Amount:    amount,
		Currency:  order.Currency,
		Reason:    input.Reason,
		Status:    "active",
		CreatedAt: time.Now().UTC(),
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO payment.seller_credits (id, user_id, amount, currency, reason, status, created_at)
		VALUES ($1,$2,$3,$4,$5,'active',$6)
	`, credit.ID, credit.UserID, credit.Amount, credit.Currency, nullableString(credit.Reason), credit.CreatedAt); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE payment.payment_orders SET status = 'credit_issued', updated_at = now() WHERE id = $1`, order.ID); err != nil {
		return nil, err
	}
	if err := r.insertAudit(ctx, tx, input.Actor, "payment.credit_owner", "payment_order", order.ID, map[string]any{"credit_id": credit.ID, "reason": input.Reason}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return credit, nil
}

func (r *PostgresAdminRepository) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id::text, auth_provider, provider_uid, coalesce(email,''), coalesce(phone,''), coalesce(display_name,''),
			status, created_at, updated_at
		FROM app_user.users
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()
	items := []User{}
	for rows.Next() {
		item, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *PostgresAdminRepository) UpdateUserStatus(ctx context.Context, input UserStatusInput) (*User, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	user, err := scanUser(tx.QueryRowContext(ctx, `
		UPDATE app_user.users
		SET status = $2, updated_at = now()
		WHERE id = $1
		RETURNING id::text, auth_provider, provider_uid, coalesce(email,''), coalesce(phone,''), coalesce(display_name,''),
			status, created_at, updated_at
	`, input.UserID, input.Status))
	if err != nil {
		return nil, err
	}
	if err := r.insertAudit(ctx, tx, input.Actor, "user."+input.Status, "user", user.ID, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return user, nil
}

func (r *PostgresAdminRepository) ListAuditLogs(ctx context.Context) ([]AuditLog, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id::text, coalesce(actor_user_id::text,''), action, coalesce(entity_type,''), coalesce(entity_id::text,''),
			coalesce(ip_address,''), coalesce(user_agent,''), coalesce(metadata,'{}'::jsonb), created_at
		FROM admin.audit_logs
		ORDER BY created_at DESC
		LIMIT 500
	`)
	if err != nil {
		return nil, fmt.Errorf("list audit logs: %w", err)
	}
	defer rows.Close()
	items := []AuditLog{}
	for rows.Next() {
		item, err := scanAuditLog(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *PostgresAdminRepository) insertAdminReview(ctx context.Context, tx *sql.Tx, adminUserID string, entityType string, entityID string, status string, notes string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO admin.admin_reviews (id, entity_type, entity_id, status, reviewed_by, notes, created_at, reviewed_at)
		VALUES ($1,$2,$3,$4,$5,$6,now(),now())
	`, uuid.NewString(), entityType, entityID, status, adminUserID, nullableString(notes))
	if err != nil {
		return fmt.Errorf("insert admin review: %w", err)
	}
	return nil
}

func (r *PostgresAdminRepository) insertAudit(ctx context.Context, tx *sql.Tx, actor ActorContext, action string, entityType string, entityID string, metadata map[string]any) error {
	payload, err := json.Marshal(cleanMetadata(metadata))
	if err != nil {
		return fmt.Errorf("marshal audit metadata: %w", err)
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO admin.audit_logs (id, actor_user_id, action, entity_type, entity_id, ip_address, user_agent, metadata, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8::jsonb,now())
	`, uuid.NewString(), actor.AdminUserID, action, nullableString(entityType), nullableString(entityID), nullableString(actor.IPAddress), nullableString(actor.UserAgent), string(payload))
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	return nil
}

func (r *PostgresAdminRepository) publish(ctx context.Context, eventType string, payload map[string]any) {
	if r.outbox == nil {
		return
	}
	_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), eventType, "admin-service", payload))
}

func markOwnerIdentityVerified(ctx context.Context, tx *sql.Tx, verificationID string) error {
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

func markPropertyDocumentApproved(ctx context.Context, tx *sql.Tx, propertyID string, lawyerReviewed bool) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO verification.property_trust_scores (property_id, documents_uploaded, lawyer_reviewed, score, updated_at)
		VALUES ($1,true,$2, CASE WHEN $2 THEN 30 ELSE 15 END, now())
		ON CONFLICT (property_id) DO UPDATE
		SET documents_uploaded = true,
			lawyer_reviewed = verification.property_trust_scores.lawyer_reviewed OR $2,
			score = verification.property_trust_scores.score
				+ CASE WHEN verification.property_trust_scores.documents_uploaded THEN 0 ELSE 15 END
				+ CASE WHEN $2 AND NOT verification.property_trust_scores.lawyer_reviewed THEN 15 ELSE 0 END,
			updated_at = now()
	`, propertyID, lawyerReviewed)
	if err != nil {
		return fmt.Errorf("update property document trust score: %w", err)
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func listingSelectSQL() string {
	return `
		SELECT p.id::text, p.owner_user_id::text, p.slug, p.title, coalesce(p.description,''), p.property_type,
			p.sale_or_rent, p.status, coalesce(p.price_lkr,0)::text, p.ai_tour_available, p.created_at,
			p.updated_at, p.published_at
		FROM listing.properties p
	`
}

func scanListing(scanner rowScanner) (*Listing, error) {
	var item Listing
	var price string
	var publishedAt sql.NullTime
	if err := scanner.Scan(&item.ID, &item.OwnerUserID, &item.Slug, &item.Title, &item.Description, &item.PropertyType,
		&item.SaleOrRent, &item.Status, &price, &item.AITourAvailable, &item.CreatedAt, &item.UpdatedAt, &publishedAt); err != nil {
		return nil, err
	}
	item.PriceLKR = parseNumber(price)
	if publishedAt.Valid {
		item.PublishedAt = &publishedAt.Time
	}
	return &item, nil
}

func scanOwnerVerification(scanner rowScanner) (*OwnerVerification, error) {
	var item OwnerVerification
	var submittedAt, reviewedAt sql.NullTime
	if err := scanner.Scan(&item.ID, &item.UserID, &item.Status, &item.VerificationType, &submittedAt, &item.ReviewedBy,
		&reviewedAt, &item.RejectionReason, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return nil, err
	}
	if submittedAt.Valid {
		item.SubmittedAt = &submittedAt.Time
	}
	if reviewedAt.Valid {
		item.ReviewedAt = &reviewedAt.Time
	}
	return &item, nil
}

func scanPropertyDocument(scanner rowScanner) (*PropertyDocument, error) {
	var item PropertyDocument
	var reviewedAt sql.NullTime
	if err := scanner.Scan(&item.ID, &item.PropertyID, &item.OwnerUserID, &item.DocumentType, &item.MediaAssetID,
		&item.Status, &item.ReviewedBy, &reviewedAt, &item.RejectionReason, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return nil, err
	}
	if reviewedAt.Valid {
		item.ReviewedAt = &reviewedAt.Time
	}
	return &item, nil
}

func tourJobSelectSQL() string {
	return `
		SELECT j.id::text, j.property_id::text, j.video_media_asset_id::text, j.status, coalesce(j.quality_score,0)::text,
			coalesce(j.failure_reason,''), coalesce(j.payment_order_id::text,''), j.created_by::text, j.created_at,
			j.updated_at, j.started_at, j.completed_at
		FROM tour.tour_jobs j
	`
}

func scanTourJob(scanner rowScanner) (*TourJob, error) {
	var item TourJob
	var score string
	var startedAt, completedAt sql.NullTime
	if err := scanner.Scan(&item.ID, &item.PropertyID, &item.VideoMediaAssetID, &item.Status, &score, &item.FailureReason,
		&item.PaymentOrderID, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt, &startedAt, &completedAt); err != nil {
		return nil, err
	}
	item.QualityScore = parseNumber(score)
	if startedAt.Valid {
		item.StartedAt = &startedAt.Time
	}
	if completedAt.Valid {
		item.CompletedAt = &completedAt.Time
	}
	return &item, nil
}

func paymentSelectSQL() string {
	return `
		SELECT o.id::text, o.user_id::text, coalesce(o.property_id::text,''), o.purpose, o.amount::text, o.currency,
			o.status, o.provider, coalesce(o.provider_order_id,''), o.created_at, o.updated_at
		FROM payment.payment_orders o
	`
}

func scanPaymentOrder(scanner rowScanner) (*PaymentOrder, error) {
	var item PaymentOrder
	var amount string
	if err := scanner.Scan(&item.ID, &item.UserID, &item.PropertyID, &item.Purpose, &amount, &item.Currency, &item.Status,
		&item.Provider, &item.ProviderOrderID, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return nil, err
	}
	item.Amount = parseNumber(amount)
	return &item, nil
}

func scanUser(scanner rowScanner) (*User, error) {
	var item User
	if err := scanner.Scan(&item.ID, &item.AuthProvider, &item.ProviderUID, &item.Email, &item.Phone, &item.DisplayName,
		&item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return nil, err
	}
	return &item, nil
}

func scanAuditLog(scanner rowScanner) (*AuditLog, error) {
	var item AuditLog
	var payload []byte
	if err := scanner.Scan(&item.ID, &item.ActorUserID, &item.Action, &item.EntityType, &item.EntityID, &item.IPAddress,
		&item.UserAgent, &payload, &item.CreatedAt); err != nil {
		return nil, err
	}
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &item.Metadata)
	}
	return &item, nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func cleanMetadata(metadata map[string]any) map[string]any {
	if metadata == nil {
		return map[string]any{}
	}
	clean := map[string]any{}
	for key, value := range metadata {
		if value == nil || value == "" {
			continue
		}
		clean[key] = value
	}
	return clean
}

func parseNumber(value string) float64 {
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return parsed
}
