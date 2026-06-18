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

type PostgresLeadRepository struct {
	db     *sql.DB
	outbox EventOutbox
}

func NewPostgresLeadRepository(db *sql.DB, outbox EventOutbox) *PostgresLeadRepository {
	return &PostgresLeadRepository{db: db, outbox: outbox}
}

func (r *PostgresLeadRepository) CreateAnonymousLead(ctx context.Context, input AnonymousLeadInput) (*Lead, error) {
	if strings.TrimSpace(input.PropertyID) == "" || strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Phone) == "" || strings.TrimSpace(input.Message) == "" {
		return nil, errors.New("property_id, name, phone and message are required")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var ownerUserID string
	if err := tx.QueryRowContext(ctx, `
		SELECT owner_user_id
		FROM listing.properties
		WHERE id = $1 AND status = 'published'
	`, input.PropertyID).Scan(&ownerUserID); err != nil {
		return nil, fmt.Errorf("find published listing owner: %w", err)
	}

	now := time.Now().UTC()
	lead := &Lead{}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO lead.leads (
			id, property_id, buyer_user_id, owner_user_id, visitor_id, name, email, phone, message, source, status, created_at, updated_at
		)
		VALUES ($1,$2,NULL,$3,$4,$5,$6,$7,$8,$9,'new',$10,$10)
		RETURNING id, property_id, buyer_user_id, owner_user_id, coalesce(visitor_id,''), coalesce(name,''),
			coalesce(email,''), coalesce(phone,''), coalesce(message,''), coalesce(source,''), status, created_at, updated_at
	`, uuid.NewString(), input.PropertyID, ownerUserID, input.VisitorID, strings.TrimSpace(input.Name),
		strings.TrimSpace(input.Email), strings.TrimSpace(input.Phone), strings.TrimSpace(input.Message),
		defaultString(input.Source, "property_page"), now).Scan(
		&lead.ID, &lead.PropertyID, &lead.BuyerUserID, &lead.OwnerUserID, &lead.VisitorID,
		&lead.Name, &lead.Email, &lead.Phone, &lead.Message, &lead.Source, &lead.Status,
		&lead.CreatedAt, &lead.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert anonymous lead: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if r.outbox != nil {
		_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), events.LeadCreatedV1, "lead-service", map[string]any{
			"lead_id":     lead.ID,
			"property_id": lead.PropertyID,
			"owner_id":    lead.OwnerUserID,
		}))
		_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), events.NotificationRequestedV1, "lead-service", map[string]any{
			"template_key": events.LeadCreatedV1,
			"user_id":      lead.OwnerUserID,
			"lead_id":      lead.ID,
			"property_id":  lead.PropertyID,
		}))
	}
	return lead, nil
}

func (r *PostgresLeadRepository) ListOwnerLeads(ctx context.Context, ownerUserID string) ([]Lead, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, property_id, buyer_user_id, owner_user_id, coalesce(visitor_id,''), coalesce(name,''),
			coalesce(email,''), coalesce(phone,''), coalesce(message,''), coalesce(source,''), status, created_at, updated_at
		FROM lead.leads
		WHERE owner_user_id = $1
		ORDER BY created_at DESC
	`, ownerUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	leads := []Lead{}
	for rows.Next() {
		var lead Lead
		if err := rows.Scan(&lead.ID, &lead.PropertyID, &lead.BuyerUserID, &lead.OwnerUserID, &lead.VisitorID,
			&lead.Name, &lead.Email, &lead.Phone, &lead.Message, &lead.Source, &lead.Status,
			&lead.CreatedAt, &lead.UpdatedAt); err != nil {
			return nil, err
		}
		leads = append(leads, lead)
	}
	return leads, rows.Err()
}

func (r *PostgresLeadRepository) GetOwnerLead(ctx context.Context, ownerUserID string, leadID string) (*Lead, error) {
	lead := &Lead{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, property_id, buyer_user_id, owner_user_id, coalesce(visitor_id,''), coalesce(name,''),
			coalesce(email,''), coalesce(phone,''), coalesce(message,''), coalesce(source,''), status, created_at, updated_at
		FROM lead.leads
		WHERE id = $1 AND owner_user_id = $2
	`, leadID, ownerUserID).Scan(&lead.ID, &lead.PropertyID, &lead.BuyerUserID, &lead.OwnerUserID, &lead.VisitorID,
		&lead.Name, &lead.Email, &lead.Phone, &lead.Message, &lead.Source, &lead.Status,
		&lead.CreatedAt, &lead.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return lead, nil
}

func (r *PostgresLeadRepository) UpdateOwnerLeadStatus(ctx context.Context, ownerUserID string, leadID string, status string) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE lead.leads
		SET status = $3, updated_at = now()
		WHERE id = $1 AND owner_user_id = $2
	`, leadID, ownerUserID, status)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func defaultString(value string, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
