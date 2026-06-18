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

type PostgresListingRepository struct {
	db     *sql.DB
	outbox EventOutbox
}

func NewPostgresListingRepository(db *sql.DB, outboxes ...EventOutbox) *PostgresListingRepository {
	var outbox EventOutbox
	if len(outboxes) > 0 {
		outbox = outboxes[0]
	}
	return &PostgresListingRepository{db: db, outbox: outbox}
}

func (r *PostgresListingRepository) CreateProperty(ctx context.Context, input CreatePropertyInput) (*Property, error) {
	if input.OwnerUserID == "" || input.Title == "" || input.PropertyType == "" || input.SaleOrRent == "" {
		return nil, errors.New("owner_user_id, title, property_type and sale_or_rent are required")
	}
	if input.ID == "" {
		input.ID = uuid.NewString()
	}
	if input.Slug == "" {
		input.Slug = uuid.NewString()
	}
	now := time.Now().UTC()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	property := &Property{}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO listing.properties (
			id, owner_user_id, slug, title, description, property_type, sale_or_rent, status,
			price_lkr, bedrooms, bathrooms, floor_area_sqft, land_size_perches, floors,
			parking_spaces, furnished_status, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,'draft',$8,$9,$10,$11,$12,$13,$14,$15,$16,$16)
		RETURNING id, owner_user_id, slug, title, description, property_type, sale_or_rent, status,
			coalesce(price_lkr,0), coalesce(bedrooms,0), coalesce(bathrooms,0),
			coalesce(floor_area_sqft,0), coalesce(land_size_perches,0),
			coalesce(ai_tour_available,false), coalesce(featured,false), created_at, updated_at, published_at
	`, input.ID, input.OwnerUserID, input.Slug, input.Title, input.Description, input.PropertyType, input.SaleOrRent,
		input.PriceLKR, input.Bedrooms, input.Bathrooms, input.FloorAreaSQFT, input.LandSizePerches, input.Floors,
		input.ParkingSpaces, input.FurnishedStatus, now).Scan(
		&property.ID, &property.OwnerUserID, &property.Slug, &property.Title, &property.Description,
		&property.PropertyType, &property.SaleOrRent, &property.Status, &property.PriceLKR,
		&property.Bedrooms, &property.Bathrooms, &property.FloorAreaSQFT, &property.LandSizePerches,
		&property.AITourAvailable, &property.Featured, &property.CreatedAt, &property.UpdatedAt, &property.PublishedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert listing property: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO listing.property_locations (
			property_id, country, province, district, city, area, address_private,
			latitude_private, longitude_private, latitude_public, longitude_public,
			location_privacy, exact_location_reveal_policy, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$14)
	`, property.ID, defaultString(input.Country, "Sri Lanka"), input.Province, input.District, input.City, input.Area,
		input.AddressPrivate, input.LatitudePrivate, input.LongitudePrivate, input.LatitudePublic, input.LongitudePublic,
		defaultString(input.LocationPrivacy, "approximate"), defaultString(input.ExactLocationRevealPolicy, "owner_approval"), now); err != nil {
		return nil, fmt.Errorf("insert listing location: %w", err)
	}

	for _, feature := range input.Features {
		if feature.Key == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO listing.property_features (property_id, feature_key, feature_value, created_at)
			VALUES ($1,$2,$3,$4)
		`, property.ID, feature.Key, feature.Value, now); err != nil {
			return nil, fmt.Errorf("insert listing feature: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO verification.property_trust_scores (property_id, email_verified, score, updated_at)
		VALUES ($1, true, 10, $2)
		ON CONFLICT (property_id) DO NOTHING
	`, property.ID, now); err != nil {
		return nil, fmt.Errorf("insert trust score seed: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return property, nil
}

func (r *PostgresListingRepository) SearchPublished(ctx context.Context, filters SearchFilters) ([]PublicListing, error) {
	query, args := BuildPublishedSearchQuery(filters)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("search published listings: %w", err)
	}
	defer rows.Close()

	return scanPublicListings(rows)
}

func (r *PostgresListingRepository) GetPublicBySlug(ctx context.Context, slug string) (*PublicListing, error) {
	query, args := BuildPublishedSearchQuery(SearchFilters{PageSize: 1})
	args = append(args, slug)
	query = strings.Replace(query, "WHERE p.status = 'published'", fmt.Sprintf("WHERE p.status = 'published' AND p.slug = $%d", len(args)), 1)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get public listing: %w", err)
	}
	defer rows.Close()
	items, err := scanPublicListings(rows)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, sql.ErrNoRows
	}
	return &items[0], nil
}

func (r *PostgresListingRepository) ListOwnerProperties(ctx context.Context, ownerUserID string) ([]Property, error) {
	rows, err := r.db.QueryContext(ctx, propertySelectSQL()+`
		WHERE owner_user_id = $1
		ORDER BY created_at DESC
	`, ownerUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProperties(rows)
}

func (r *PostgresListingRepository) GetOwnerProperty(ctx context.Context, ownerUserID string, propertyID string) (*Property, error) {
	return scanProperty(r.db.QueryRowContext(ctx, propertySelectSQL()+`
		WHERE id = $1 AND owner_user_id = $2
	`, propertyID, ownerUserID))
}

func (r *PostgresListingRepository) UpdateOwnerProperty(ctx context.Context, ownerUserID string, propertyID string, input UpdatePropertyInput) (*Property, error) {
	return scanProperty(r.db.QueryRowContext(ctx, `
		UPDATE listing.properties
		SET title = coalesce($3, title),
			description = coalesce($4, description),
			property_type = coalesce($5, property_type),
			sale_or_rent = coalesce($6, sale_or_rent),
			price_lkr = coalesce($7, price_lkr),
			bedrooms = coalesce($8, bedrooms),
			bathrooms = coalesce($9, bathrooms),
			floor_area_sqft = coalesce($10, floor_area_sqft),
			land_size_perches = coalesce($11, land_size_perches),
			updated_at = now()
		WHERE id = $1 AND owner_user_id = $2 AND status IN ('draft','rejected','unpublished')
		RETURNING id, owner_user_id, slug, title, coalesce(description,''), property_type, sale_or_rent, status,
			coalesce(price_lkr,0), coalesce(bedrooms,0), coalesce(bathrooms,0),
			coalesce(floor_area_sqft,0), coalesce(land_size_perches,0),
			coalesce(ai_tour_available,false), coalesce(featured,false), created_at, updated_at, published_at
	`, propertyID, ownerUserID, input.Title, input.Description, input.PropertyType, input.SaleOrRent,
		input.PriceLKR, input.Bedrooms, input.Bathrooms, input.FloorAreaSQFT, input.LandSizePerches))
}

func (r *PostgresListingRepository) DeleteDraftProperty(ctx context.Context, ownerUserID string, propertyID string) error {
	result, err := r.db.ExecContext(ctx, `
		DELETE FROM listing.properties
		WHERE id = $1 AND owner_user_id = $2 AND status = 'draft'
	`, propertyID, ownerUserID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (r *PostgresListingRepository) UpdateOwnerStatus(ctx context.Context, ownerUserID string, propertyID string, status string) error {
	var returnedOwnerID string
	err := r.db.QueryRowContext(ctx, `
		UPDATE listing.properties
		SET status = $3,
			published_at = CASE WHEN $3 = 'published' THEN now() ELSE published_at END,
			updated_at = now()
		WHERE id = $1 AND owner_user_id = $2
		RETURNING owner_user_id::text
	`, propertyID, ownerUserID, status).Scan(&returnedOwnerID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sql.ErrNoRows
		}
		return fmt.Errorf("update owner listing status: %w", err)
	}
	if status == "published" && r.outbox != nil {
		_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), events.ListingPublishedV1, "listing-service", map[string]any{
			"property_id": propertyID,
			"user_id":     returnedOwnerID,
		}))
	}
	return nil
}

func defaultString(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func propertySelectSQL() string {
	return `
		SELECT id, owner_user_id, slug, title, coalesce(description,''), property_type, sale_or_rent, status,
			coalesce(price_lkr,0), coalesce(bedrooms,0), coalesce(bathrooms,0),
			coalesce(floor_area_sqft,0), coalesce(land_size_perches,0),
			coalesce(ai_tour_available,false), coalesce(featured,false), created_at, updated_at, published_at
		FROM listing.properties
	`
}

func scanProperties(rows *sql.Rows) ([]Property, error) {
	items := []Property{}
	for rows.Next() {
		item, err := scanProperty(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProperty(scanner rowScanner) (*Property, error) {
	property := &Property{}
	if err := scanner.Scan(
		&property.ID, &property.OwnerUserID, &property.Slug, &property.Title, &property.Description,
		&property.PropertyType, &property.SaleOrRent, &property.Status, &property.PriceLKR,
		&property.Bedrooms, &property.Bathrooms, &property.FloorAreaSQFT, &property.LandSizePerches,
		&property.AITourAvailable, &property.Featured, &property.CreatedAt, &property.UpdatedAt, &property.PublishedAt,
	); err != nil {
		return nil, err
	}
	return property, nil
}

func scanPublicListings(rows *sql.Rows) ([]PublicListing, error) {
	listings := []PublicListing{}
	for rows.Next() {
		var listing PublicListing
		var trust TrustScore
		if err := rows.Scan(
			&listing.ID, &listing.Slug, &listing.Title, &listing.Description, &listing.PropertyType,
			&listing.SaleOrRent, &listing.PriceLKR, &listing.Bedrooms, &listing.Bathrooms,
			&listing.FloorAreaSQFT, &listing.LandSizePerches, &listing.AITourAvailable,
			&listing.Featured, &listing.Country, &listing.Province, &listing.District, &listing.City,
			&listing.Area, &listing.LatitudePublic, &listing.LongitudePublic, &listing.LocationPrivacy,
			&trust.PhoneVerified, &trust.EmailVerified, &trust.OwnerIdentityVerified, &trust.DocumentsUploaded,
			&trust.LocationVerified, &trust.AITourAvailable, &trust.LawyerReviewed, &trust.Score,
			&listing.CreatedAt, &listing.PublishedAt,
		); err != nil {
			return nil, fmt.Errorf("scan public listing: %w", err)
		}
		listing.TrustScore = &trust
		listings = append(listings, listing)
	}
	return listings, rows.Err()
}
