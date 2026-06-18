package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/cryptogate/realestate/services/tour-service/internal/quality"
	"github.com/google/uuid"
)

type EventOutbox interface {
	Add(ctx context.Context, envelope events.Envelope) error
}

type PostgresTourJobRepository struct {
	db     *sql.DB
	outbox EventOutbox
}

func NewPostgresTourJobRepository(db *sql.DB, outbox EventOutbox) *PostgresTourJobRepository {
	return &PostgresTourJobRepository{db: db, outbox: outbox}
}

func (r *PostgresTourJobRepository) CreateTourJob(ctx context.Context, input CreateTourJobInput) (*TourJob, error) {
	if input.PropertyID == "" || input.OwnerUserID == "" || input.VideoMediaAssetID == "" {
		return nil, errors.New("property_id, owner_user_id and video_media_asset_id are required")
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
				AND m.media_type = 'video'
				AND m.visibility = 'private'
		)
	`, input.PropertyID, input.OwnerUserID, input.VideoMediaAssetID).Scan(&valid); err != nil {
		return nil, fmt.Errorf("validate tour job ownership/media: %w", err)
	}
	if !valid {
		return nil, sql.ErrNoRows
	}
	now := time.Now().UTC()
	job := &TourJob{}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO tour.tour_jobs (
			id, property_id, video_media_asset_id, status, created_by, created_at, updated_at
		)
		VALUES ($1,$2,$3,'pending',$4,$5,$5)
		RETURNING id, property_id, video_media_asset_id, status, coalesce(quality_score,0),
			coalesce(failure_reason,''), coalesce(payment_order_id::text,''), created_by, created_at, updated_at, started_at, completed_at
	`, uuid.NewString(), input.PropertyID, input.VideoMediaAssetID, input.OwnerUserID, now).Scan(
		&job.ID, &job.PropertyID, &job.VideoMediaAssetID, &job.Status, &job.QualityScore,
		&job.FailureReason, &job.PaymentOrderID, &job.CreatedBy, &job.CreatedAt, &job.UpdatedAt,
		&job.StartedAt, &job.CompletedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert tour job: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if r.outbox != nil {
		_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), events.VideoQualityCheckRequestedV1, "tour-service", map[string]any{
			"tour_job_id":          job.ID,
			"property_id":          job.PropertyID,
			"video_media_asset_id": job.VideoMediaAssetID,
		}))
	}
	return job, nil
}

func (r *PostgresTourJobRepository) GetOwnerTourJob(ctx context.Context, ownerUserID string, tourJobID string) (*TourJob, error) {
	return scanTourJob(r.db.QueryRowContext(ctx, tourJobSelectSQL()+`
		WHERE id = $1 AND created_by = $2
	`, tourJobID, ownerUserID))
}

func (r *PostgresTourJobRepository) CancelOwnerTourJob(ctx context.Context, ownerUserID string, tourJobID string) (*TourJob, error) {
	return scanTourJob(r.db.QueryRowContext(ctx, `
		UPDATE tour.tour_jobs
		SET status = 'cancelled', updated_at = now()
		WHERE id = $1 AND created_by = $2 AND status NOT IN ('published','cancelled')
		RETURNING id, property_id, video_media_asset_id, status, coalesce(quality_score,0),
			coalesce(failure_reason,''), coalesce(payment_order_id::text,''), created_by, created_at, updated_at, started_at, completed_at
	`, tourJobID, ownerUserID))
}

func (r *PostgresTourJobRepository) GetPublishedTourBySlug(ctx context.Context, slug string) (*PublicTour, error) {
	tour := &PublicTour{}
	var startNodeID string
	err := r.db.QueryRowContext(ctx, `
		SELECT t.id::text, t.property_id::text, t.slug, t.status, coalesce(t.start_node_id::text,''),
			coalesce(t.manifest_storage_path,''), coalesce(t.public_asset_base_url,'')
		FROM tour.tours t
		JOIN listing.properties p ON p.id = t.property_id
		WHERE t.slug = $1 AND t.status = 'published' AND p.status = 'published'
	`, slug).Scan(&tour.ID, &tour.PropertyID, &tour.Slug, &tour.Status, &startNodeID, &tour.ManifestStoragePath, &tour.PublicAssetBaseURL)
	if err != nil {
		return nil, err
	}
	manifest, err := r.buildManifest(ctx, tour.ID, tour.PropertyID, startNodeID, tour.PublicAssetBaseURL)
	if err != nil {
		return nil, err
	}
	tour.Manifest = *manifest
	return tour, nil
}

func (r *PostgresTourJobRepository) PublishOwnerTour(ctx context.Context, ownerUserID string, tourID string) (*PublicTour, error) {
	if ownerUserID == "" {
		return nil, errors.New("owner user id is required")
	}
	if tourID == "" {
		return nil, errors.New("tour id is required")
	}
	tour := &PublicTour{}
	var startNodeID string
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	err = tx.QueryRowContext(ctx, `
		WITH owned_tour AS (
			SELECT t.id
			FROM tour.tours t
			JOIN listing.properties p ON p.id = t.property_id
			WHERE t.id = $1 AND p.owner_user_id = $2
		),
		published_tour AS (
			UPDATE tour.tours t
			SET status = 'published',
				published_at = coalesce(t.published_at, now()),
				updated_at = now()
			FROM owned_tour owned
			WHERE t.id = owned.id
				AND t.status IN ('ready_for_review', 'published')
			RETURNING t.id::text, t.property_id::text, t.slug, t.status,
				coalesce(t.start_node_id::text,''), coalesce(t.manifest_storage_path,''),
				coalesce(t.public_asset_base_url,'')
		),
		listing_badge AS (
			UPDATE listing.properties p
			SET ai_tour_available = true, updated_at = now()
			FROM published_tour t
			WHERE p.id = t.property_id
			RETURNING p.id
		)
		SELECT id, property_id, slug, status, coalesce(start_node_id,''), coalesce(manifest_storage_path,''), coalesce(public_asset_base_url,'')
		FROM published_tour
	`, tourID, ownerUserID).Scan(&tour.ID, &tour.PropertyID, &tour.Slug, &tour.Status, &startNodeID, &tour.ManifestStoragePath, &tour.PublicAssetBaseURL)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	manifest, err := r.buildManifest(ctx, tour.ID, tour.PropertyID, startNodeID, tour.PublicAssetBaseURL)
	if err != nil {
		return nil, err
	}
	tour.Manifest = *manifest
	return tour, nil
}

func (r *PostgresTourJobRepository) MarkQualityPassed(ctx context.Context, tourJobID string, qualityScore float64, paymentOrderID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE tour.tour_jobs
		SET status = 'payment_required', quality_score = $2, payment_order_id = $3, updated_at = now()
		WHERE id = $1
	`, tourJobID, qualityScore, nullableString(paymentOrderID))
	return err
}

func (r *PostgresTourJobRepository) MarkQualityFailed(ctx context.Context, tourJobID string, reason string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE tour.tour_jobs
		SET status = 'quality_failed', failure_reason = $2, updated_at = now()
		WHERE id = $1
	`, tourJobID, reason)
	return err
}

func (r *PostgresTourJobRepository) RunQualityCheck(ctx context.Context, tourJobID string, checker quality.VideoChecker) error {
	target, err := r.findQualityCheckTarget(ctx, tourJobID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	if target.Status != "pending" && target.Status != "quality_checking" {
		return nil
	}
	result, err := checker.Check(ctx, quality.VideoInput{ContentType: target.ContentType, SizeBytes: target.SizeBytes})
	if err != nil {
		return err
	}
	if !result.Passed {
		reason := strings.Join(result.Feedback, " ")
		if reason == "" {
			reason = "Video failed quality check."
		}
		if err := r.MarkQualityFailed(ctx, tourJobID, reason); err != nil {
			return err
		}
		r.publish(ctx, events.VideoQualityCheckFailedV1, map[string]any{"tour_job_id": tourJobID, "reason": reason})
		return nil
	}

	orderID := uuid.NewString()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO payment.payment_orders (
			id, user_id, property_id, purpose, amount, currency, status, provider, provider_order_id, metadata, created_at, updated_at
		)
		VALUES ($1,$2,$3,'ai_tour',25000,'LKR','payment_pending','mock',$4,$5::jsonb,now(),now())
		ON CONFLICT (id) DO NOTHING
	`, orderID, target.CreatedBy, target.PropertyID, "mock_order_"+orderID, fmt.Sprintf(`{"tour_job_id":%q}`, tourJobID)); err != nil {
		return fmt.Errorf("create ai tour payment order: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tour.tour_jobs
		SET status = 'payment_required', quality_score = $2, payment_order_id = $3, updated_at = now()
		WHERE id = $1
	`, tourJobID, result.Score, orderID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	r.publish(ctx, events.VideoQualityCheckPassedV1, map[string]any{"tour_job_id": tourJobID})
	r.publish(ctx, events.PaymentOrderCreatedV1, map[string]any{"payment_order_id": orderID, "tour_job_id": tourJobID, "purpose": "ai_tour"})
	return nil
}

func (r *PostgresTourJobRepository) findQualityCheckTarget(ctx context.Context, tourJobID string) (*QualityCheckTarget, error) {
	target := &QualityCheckTarget{}
	err := r.db.QueryRowContext(ctx, `
		SELECT j.id::text, j.property_id::text, j.video_media_asset_id::text, j.created_by::text, j.status,
			coalesce(m.content_type,''), coalesce(m.size_bytes,0)
		FROM tour.tour_jobs j
		JOIN media.media_assets m ON m.id = j.video_media_asset_id
		WHERE j.id = $1
	`, tourJobID).Scan(&target.TourJobID, &target.PropertyID, &target.VideoMediaAssetID, &target.CreatedBy, &target.Status, &target.ContentType, &target.SizeBytes)
	return target, err
}

func (r *PostgresTourJobRepository) publish(ctx context.Context, eventType string, payload map[string]any) {
	if r.outbox == nil {
		return
	}
	_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), eventType, "tour-service", payload))
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func tourJobSelectSQL() string {
	return `
		SELECT id, property_id, video_media_asset_id, status, coalesce(quality_score,0),
			coalesce(failure_reason,''), coalesce(payment_order_id::text,''), created_by, created_at, updated_at, started_at, completed_at
		FROM tour.tour_jobs
	`
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTourJob(scanner rowScanner) (*TourJob, error) {
	job := &TourJob{}
	err := scanner.Scan(&job.ID, &job.PropertyID, &job.VideoMediaAssetID, &job.Status, &job.QualityScore,
		&job.FailureReason, &job.PaymentOrderID, &job.CreatedBy, &job.CreatedAt, &job.UpdatedAt,
		&job.StartedAt, &job.CompletedAt)
	return job, err
}

func (r *PostgresTourJobRepository) buildManifest(ctx context.Context, tourID string, propertyID string, startNodeID string, baseURL string) (*TourManifest, error) {
	rooms, err := r.manifestRooms(ctx, tourID)
	if err != nil {
		return nil, err
	}
	nodes, err := r.manifestNodes(ctx, tourID)
	if err != nil {
		return nil, err
	}
	hotspots, err := r.manifestHotspots(ctx, tourID)
	if err != nil {
		return nil, err
	}
	assetURL := baseURL + "/assets/model.splat"
	var assetFormat string
	if err := r.db.QueryRowContext(ctx, `
		SELECT coalesce(public_url,''), coalesce(format,'')
		FROM tour.tour_assets
		WHERE tour_id = $1 AND asset_type = 'gaussian_splat'
		ORDER BY created_at DESC
		LIMIT 1
	`, tourID).Scan(&assetURL, &assetFormat); err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	if assetFormat == "" {
		assetFormat = "splat"
	}
	return &TourManifest{
		TourID:      tourID,
		PropertyID:  propertyID,
		Version:     1,
		Asset:       ManifestAsset{Type: "gaussian_splat", Format: assetFormat, URL: assetURL},
		StartNodeID: startNodeID,
		Rooms:       rooms,
		Nodes:       nodes,
		Hotspots:    hotspots,
	}, nil
}

func (r *PostgresTourJobRepository) manifestRooms(ctx context.Context, tourID string) ([]ManifestRoom, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id::text, coalesce(name,''), coalesce(room_type,'')
		FROM tour.tour_rooms
		WHERE tour_id = $1
		ORDER BY sort_order ASC NULLS LAST, created_at ASC
	`, tourID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	rooms := []ManifestRoom{}
	for rows.Next() {
		var room ManifestRoom
		if err := rows.Scan(&room.ID, &room.Name, &room.Type); err != nil {
			return nil, err
		}
		room.NodeIDs, err = r.roomNodeIDs(ctx, tourID, room.ID)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}
	return rooms, rows.Err()
}

func (r *PostgresTourJobRepository) roomNodeIDs(ctx context.Context, tourID string, roomID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id::text
		FROM tour.tour_nodes
		WHERE tour_id = $1 AND room_id = $2
		ORDER BY sort_order ASC NULLS LAST, created_at ASC
	`, tourID, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *PostgresTourJobRepository) manifestNodes(ctx context.Context, tourID string) ([]ManifestNode, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id::text, coalesce(room_id::text,''), position_x::float8, position_y::float8, position_z::float8,
			coalesce(rotation_x,0)::float8, coalesce(rotation_y,0)::float8, coalesce(rotation_z,0)::float8,
			coalesce(thumbnail_url,'')
		FROM tour.tour_nodes
		WHERE tour_id = $1
		ORDER BY sort_order ASC NULLS LAST, created_at ASC
	`, tourID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	nodes := []ManifestNode{}
	for rows.Next() {
		var node ManifestNode
		var px, py, pz, rx, ry, rz float64
		if err := rows.Scan(&node.ID, &node.RoomID, &px, &py, &pz, &rx, &ry, &rz, &node.ThumbnailURL); err != nil {
			return nil, err
		}
		node.Position = []float64{px, py, pz}
		node.Rotation = []float64{rx, ry, rz}
		next, err := r.nodeNextIDs(ctx, tourID, node.ID)
		if err != nil {
			return nil, err
		}
		node.Next = next
		nodes = append(nodes, node)
	}
	return nodes, rows.Err()
}

func (r *PostgresTourJobRepository) nodeNextIDs(ctx context.Context, tourID string, nodeID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT to_node_id::text
		FROM tour.tour_node_edges
		WHERE tour_id = $1 AND from_node_id = $2
		ORDER BY created_at ASC
	`, tourID, nodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	next := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		next = append(next, id)
	}
	return next, rows.Err()
}

func (r *PostgresTourJobRepository) manifestHotspots(ctx context.Context, tourID string) ([]ManifestHotspot, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id::text, coalesce(node_id::text,''), label, coalesce(description,''), hotspot_type,
			coalesce(position_x,0)::float8, coalesce(position_y,0)::float8, coalesce(position_z,0)::float8
		FROM tour.tour_hotspots
		WHERE tour_id = $1
		ORDER BY created_at ASC
	`, tourID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	hotspots := []ManifestHotspot{}
	for rows.Next() {
		var hotspot ManifestHotspot
		var x, y, z float64
		if err := rows.Scan(&hotspot.ID, &hotspot.NodeID, &hotspot.Label, &hotspot.Description, &hotspot.Type, &x, &y, &z); err != nil {
			return nil, err
		}
		hotspot.Position = []float64{x, y, z}
		hotspots = append(hotspots, hotspot)
	}
	return hotspots, rows.Err()
}
