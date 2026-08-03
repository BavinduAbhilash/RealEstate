package analyticsdb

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

type PostgresAnalyticsRepository struct {
	db     *sql.DB
	outbox EventOutbox
}

func NewPostgresAnalyticsRepository(db *sql.DB, outbox EventOutbox) *PostgresAnalyticsRepository {
	return &PostgresAnalyticsRepository{db: db, outbox: outbox}
}

func (r *PostgresAnalyticsRepository) RecordEvent(ctx context.Context, input EventInput) (*Event, error) {
	if input.EventType == "" {
		return nil, errors.New("event_type is required")
	}
	payload := input.EventPayload
	if len(payload) == 0 {
		payload = []byte("{}")
	}
	now := time.Now().UTC()
	event := &Event{}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	err = tx.QueryRowContext(ctx, `
		INSERT INTO analytics.events (
			id, property_id, tour_id, user_id, anonymous_id, event_type, event_payload, ip_hash, user_agent, created_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb,$8,$9,$10)
		RETURNING id, coalesce(property_id::text,''), coalesce(tour_id::text,''), coalesce(user_id::text,''), coalesce(anonymous_id,''), event_type, created_at
	`, uuid.NewString(), nullableString(input.PropertyID), nullableString(input.TourID), nullableString(input.UserID), input.AnonymousID,
		input.EventType, string(payload), input.IPHash, input.UserAgent, now).Scan(
		&event.ID, &event.PropertyID, &event.TourID, &event.UserID, &event.AnonymousID, &event.EventType, &event.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert analytics event: %w", err)
	}
	if input.PropertyID != "" {
		if err := upsertDailyStats(ctx, tx, input.PropertyID, input.EventType, now); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if r.outbox != nil {
		_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), events.AnalyticsEventRecordedV1, "analytics-service", map[string]any{
			"event_id":   event.ID,
			"event_type": event.EventType,
		}))
	}
	return event, nil
}

func (r *PostgresAnalyticsRepository) OwnerListingAnalytics(ctx context.Context, ownerUserID string, propertyID string) (*OwnerListingAnalytics, error) {
	if ownerUserID == "" {
		return nil, errors.New("owner user id is required")
	}
	if propertyID == "" {
		return nil, errors.New("property id is required")
	}
	var ownedPropertyID string
	if err := r.db.QueryRowContext(ctx, `
		SELECT id::text
		FROM listing.properties
		WHERE id = $1 AND owner_user_id = $2
	`, propertyID, ownerUserID).Scan(&ownedPropertyID); err != nil {
		return nil, err
	}
	analytics := &OwnerListingAnalytics{PropertyID: ownedPropertyID}
	if err := r.db.QueryRowContext(ctx, `
		SELECT
			coalesce(sum(views), 0)::int,
			coalesce(sum(tour_opens), 0)::int,
			coalesce(sum(leads), 0)::int,
			coalesce(sum(saves), 0)::int,
			coalesce(sum(unique_visitors), 0)::int
		FROM analytics.daily_property_stats
		WHERE property_id = $1
	`, propertyID).Scan(&analytics.Views, &analytics.TourOpens, &analytics.Leads, &analytics.Saves, &analytics.UniqueVisitors); err != nil {
		return nil, fmt.Errorf("select owner listing analytics totals: %w", err)
	}
	daily, err := r.propertyDailyStats(ctx, propertyID)
	if err != nil {
		return nil, err
	}
	analytics.Daily = daily
	return analytics, nil
}

func (r *PostgresAnalyticsRepository) AdminAnalyticsOverview(ctx context.Context) (*AdminAnalyticsOverview, error) {
	overview := &AdminAnalyticsOverview{}
	if err := r.db.QueryRowContext(ctx, `
		SELECT
			count(*)::int,
			count(*) FILTER (WHERE event_type = 'listing_view')::int,
			count(*) FILTER (WHERE event_type = 'tour_open')::int,
			count(*) FILTER (WHERE event_type = 'lead_submitted')::int,
			count(*) FILTER (WHERE event_type = 'contact_owner_click')::int,
			count(*) FILTER (WHERE event_type = 'whatsapp_click')::int,
			count(DISTINCT NULLIF(anonymous_id, ''))::int
		FROM analytics.events
	`).Scan(
		&overview.TotalEvents,
		&overview.ListingViews,
		&overview.TourOpens,
		&overview.LeadsSubmitted,
		&overview.ContactClicks,
		&overview.WhatsAppClicks,
		&overview.UniqueVisitors,
	); err != nil {
		return nil, fmt.Errorf("select admin analytics overview: %w", err)
	}
	daily, err := r.platformDailyStats(ctx)
	if err != nil {
		return nil, err
	}
	overview.DailyProperties = daily
	return overview, nil
}

func (r *PostgresAnalyticsRepository) propertyDailyStats(ctx context.Context, propertyID string) ([]DailyPropertyStat, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT property_id::text, date, views, tour_opens, leads, saves, unique_visitors
		FROM analytics.daily_property_stats
		WHERE property_id = $1
		ORDER BY date DESC
		LIMIT 90
	`, propertyID)
	if err != nil {
		return nil, fmt.Errorf("select owner listing analytics daily stats: %w", err)
	}
	defer rows.Close()
	return scanDailyPropertyStats(rows)
}

func (r *PostgresAnalyticsRepository) platformDailyStats(ctx context.Context) ([]DailyPropertyStat, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			'' AS property_id,
			date,
			coalesce(sum(views), 0)::int,
			coalesce(sum(tour_opens), 0)::int,
			coalesce(sum(leads), 0)::int,
			coalesce(sum(saves), 0)::int,
			coalesce(sum(unique_visitors), 0)::int
		FROM analytics.daily_property_stats
		GROUP BY date
		ORDER BY date DESC
		LIMIT 90
	`)
	if err != nil {
		return nil, fmt.Errorf("select admin analytics daily stats: %w", err)
	}
	defer rows.Close()
	return scanDailyPropertyStats(rows)
}

func scanDailyPropertyStats(rows *sql.Rows) ([]DailyPropertyStat, error) {
	var stats []DailyPropertyStat
	for rows.Next() {
		var stat DailyPropertyStat
		if err := rows.Scan(&stat.PropertyID, &stat.Date, &stat.Views, &stat.TourOpens, &stat.Leads, &stat.Saves, &stat.UniqueVisitors); err != nil {
			return nil, err
		}
		stats = append(stats, stat)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return stats, nil
}

func upsertDailyStats(ctx context.Context, tx *sql.Tx, propertyID string, eventType string, now time.Time) error {
	views, tours, leads, saves := 0, 0, 0, 0
	switch eventType {
	case "listing_view":
		views = 1
	case "tour_open":
		tours = 1
	case "lead_submitted":
		leads = 1
	case "save":
		saves = 1
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO analytics.daily_property_stats (property_id, date, views, tour_opens, leads, saves, unique_visitors)
		VALUES ($1,$2,$3,$4,$5,$6,0)
		ON CONFLICT (property_id, date) DO UPDATE
		SET views = analytics.daily_property_stats.views + EXCLUDED.views,
			tour_opens = analytics.daily_property_stats.tour_opens + EXCLUDED.tour_opens,
			leads = analytics.daily_property_stats.leads + EXCLUDED.leads,
			saves = analytics.daily_property_stats.saves + EXCLUDED.saves
	`, propertyID, now.Format("2006-01-02"), views, tours, leads, saves)
	if err != nil {
		return fmt.Errorf("upsert daily property stats: %w", err)
	}
	return nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
