package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/services/ai-metadata-service/internal/provider"
	"github.com/google/uuid"
)

type EventOutbox interface {
	Add(ctx context.Context, envelope events.Envelope) error
}

type PostgresMetadataRepository struct {
	db       *sql.DB
	outbox   EventOutbox
	provider provider.AIMetadataProvider
}

func NewPostgresMetadataRepository(db *sql.DB, outbox EventOutbox, provider provider.AIMetadataProvider) *PostgresMetadataRepository {
	return &PostgresMetadataRepository{db: db, outbox: outbox, provider: provider}
}

func (r *PostgresMetadataRepository) GenerateForWalkingEvent(ctx context.Context, envelope events.Envelope) error {
	tourID, _ := envelope.Payload["tour_id"].(string)
	if tourID == "" {
		return nil
	}
	target, err := r.findTarget(ctx, tourID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}
	description, err := r.provider.GenerateListingDescription(ctx, provider.ListingDescriptionInput{
		PropertyID: target.PropertyID,
		Language:   "en",
		Facts:      map[string]string{"title": target.Title},
	})
	if err != nil {
		return err
	}
	sinhala, err := r.provider.TranslateListing(ctx, provider.TranslateListingInput{PropertyID: target.PropertyID, SourceText: description.Description, TargetLang: "si"})
	if err != nil {
		return err
	}
	tamil, err := r.provider.TranslateListing(ctx, provider.TranslateListingInput{PropertyID: target.PropertyID, SourceText: description.Description, TargetLang: "ta"})
	if err != nil {
		return err
	}
	rooms, err := r.provider.DetectRooms(ctx, provider.RoomDetectionInput{TourID: target.TourID})
	if err != nil {
		return err
	}
	hotspots, err := r.provider.SuggestHotspots(ctx, provider.HotspotSuggestionInput{TourID: target.TourID, Rooms: rooms.Rooms})
	if err != nil {
		return err
	}
	if err := r.saveMetadata(ctx, target, description, sinhala, tamil, rooms, hotspots); err != nil {
		return err
	}
	r.publish(ctx, events.AIMetadataCompletedV1, map[string]any{"tour_id": target.TourID, "property_id": target.PropertyID})
	r.publish(ctx, events.TourReadyForReviewV1, map[string]any{"tour_id": target.TourID, "property_id": target.PropertyID, "tour_job_id": target.TourJobID})
	r.publish(ctx, events.NotificationRequestedV1, map[string]any{"template_key": events.TourReadyForReviewV1, "user_id": r.ownerUserID(ctx, target.PropertyID), "tour_id": target.TourID, "property_id": target.PropertyID})
	return nil
}

func (r *PostgresMetadataRepository) findTarget(ctx context.Context, tourID string) (*TourMetadataTarget, error) {
	target := &TourMetadataTarget{}
	err := r.db.QueryRowContext(ctx, `
		SELECT t.id::text, t.property_id::text, j.id::text, p.title
		FROM tour.tours t
		JOIN listing.properties p ON p.id = t.property_id
		LEFT JOIN tour.tour_jobs j ON j.property_id = t.property_id
		WHERE t.id = $1
		ORDER BY j.created_at DESC
		LIMIT 1
	`, tourID).Scan(&target.TourID, &target.PropertyID, &target.TourJobID, &target.Title)
	return target, err
}

func (r *PostgresMetadataRepository) saveMetadata(ctx context.Context, target *TourMetadataTarget, description *provider.ListingDescriptionOutput, sinhala *provider.TranslateListingOutput, tamil *provider.TranslateListingOutput, rooms *provider.RoomDetectionOutput, hotspots *provider.HotspotSuggestionOutput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if err := insertAIJob(ctx, tx, target, "listing_description", map[string]any{"title": target.Title}, description); err != nil {
		return err
	}
	if err := insertGeneratedMetadata(ctx, tx, target, "listing_description", "en", description); err != nil {
		return err
	}
	if err := upsertTranslation(ctx, tx, target.PropertyID, "si", target.Title, sinhala.TranslatedText); err != nil {
		return err
	}
	if err := upsertTranslation(ctx, tx, target.PropertyID, "ta", target.Title, tamil.TranslatedText); err != nil {
		return err
	}
	if err := insertGeneratedMetadata(ctx, tx, target, "room_detection", "", rooms); err != nil {
		return err
	}
	if err := insertGeneratedMetadata(ctx, tx, target, "hotspot_suggestions", "", hotspots); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tour.tours
		SET status = 'ready_for_review', updated_at = now()
		WHERE id = $1
	`, target.TourID); err != nil {
		return err
	}
	if target.TourJobID != "" {
		if _, err := tx.ExecContext(ctx, `
			UPDATE tour.tour_jobs
			SET status = 'ready_for_review', completed_at = coalesce(completed_at, now()), updated_at = now()
			WHERE id = $1
		`, target.TourJobID); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE listing.properties
		SET ai_tour_available = true, updated_at = now()
		WHERE id = $1
	`, target.PropertyID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO verification.property_trust_scores (property_id, ai_tour_available, score, updated_at)
		VALUES ($1,true,15,now())
		ON CONFLICT (property_id) DO UPDATE
		SET ai_tour_available = true,
			score = verification.property_trust_scores.score + CASE WHEN verification.property_trust_scores.ai_tour_available THEN 0 ELSE 15 END,
			updated_at = now()
	`, target.PropertyID); err != nil {
		return err
	}
	return tx.Commit()
}

func insertAIJob(ctx context.Context, tx *sql.Tx, target *TourMetadataTarget, jobType string, input any, output any) error {
	inputPayload, _ := json.Marshal(input)
	outputPayload, _ := json.Marshal(output)
	_, err := tx.ExecContext(ctx, `
		INSERT INTO ai.ai_jobs (id, property_id, tour_id, job_type, provider_name, status, input_payload, output_payload, created_at, updated_at)
		VALUES ($1,$2,$3,$4,'mock','completed',$5::jsonb,$6::jsonb,now(),now())
	`, uuid.NewString(), target.PropertyID, target.TourID, jobType, string(inputPayload), string(outputPayload))
	if err != nil {
		return fmt.Errorf("insert ai job: %w", err)
	}
	return nil
}

func insertGeneratedMetadata(ctx context.Context, tx *sql.Tx, target *TourMetadataTarget, metadataType string, language string, content any) error {
	payload, _ := json.Marshal(content)
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM ai.generated_metadata
		WHERE property_id = $1 AND coalesce(tour_id::text,'') = $2 AND metadata_type = $3 AND coalesce(language_code,'') = $4
	`, target.PropertyID, target.TourID, metadataType, language); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO ai.generated_metadata (id, property_id, tour_id, metadata_type, language_code, content, reviewed, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6::jsonb,false,now(),now())
	`, uuid.NewString(), target.PropertyID, target.TourID, metadataType, nullableString(language), string(payload))
	return err
}

func upsertTranslation(ctx context.Context, tx *sql.Tx, propertyID string, language string, title string, description string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO listing.property_translations (id, property_id, language_code, title, description, ai_generated, reviewed_by_owner, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,true,false,now(),now())
		ON CONFLICT (property_id, language_code) DO UPDATE
		SET title = EXCLUDED.title,
			description = EXCLUDED.description,
			ai_generated = true,
			updated_at = now()
	`, uuid.NewString(), propertyID, language, title, description)
	return err
}

func (r *PostgresMetadataRepository) ownerUserID(ctx context.Context, propertyID string) string {
	var userID string
	_ = r.db.QueryRowContext(ctx, `SELECT owner_user_id::text FROM listing.properties WHERE id = $1`, propertyID).Scan(&userID)
	return userID
}

func (r *PostgresMetadataRepository) publish(ctx context.Context, eventType string, payload map[string]any) {
	if r.outbox == nil {
		return
	}
	_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), eventType, "ai-metadata-service", payload))
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
