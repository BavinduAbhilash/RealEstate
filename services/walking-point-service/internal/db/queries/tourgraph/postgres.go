package tourgraphdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/cryptogate/realestate/packages/go-common/events"
	"github.com/google/uuid"
)

type EventOutbox interface {
	Add(ctx context.Context, envelope events.Envelope) error
}

type PostgresWalkingRepository struct {
	db     *sql.DB
	outbox EventOutbox
}

func NewPostgresWalkingRepository(db *sql.DB, outbox EventOutbox) *PostgresWalkingRepository {
	return &PostgresWalkingRepository{db: db, outbox: outbox}
}

func (r *PostgresWalkingRepository) ListOwnerTourGraph(ctx context.Context, ownerUserID string, tourID string) (*TourGraph, error) {
	if ownerUserID == "" {
		return nil, errors.New("owner user id is required")
	}
	if tourID == "" {
		return nil, errors.New("tour id is required")
	}
	var ownedTourID string
	if err := r.db.QueryRowContext(ctx, `
		SELECT t.id::text
		FROM tour.tours t
		JOIN listing.properties p ON p.id = t.property_id
		WHERE t.id = $1 AND p.owner_user_id = $2
	`, tourID, ownerUserID).Scan(&ownedTourID); err != nil {
		return nil, err
	}
	nodes, err := r.listTourNodes(ctx, tourID)
	if err != nil {
		return nil, err
	}
	edges, err := r.listTourEdges(ctx, tourID)
	if err != nil {
		return nil, err
	}
	return &TourGraph{TourID: ownedTourID, Nodes: nodes, Edges: edges}, nil
}

func (r *PostgresWalkingRepository) CreateOwnerTourNode(ctx context.Context, input CreateTourNodeInput) (*TourNode, error) {
	if input.OwnerUserID == "" {
		return nil, errors.New("owner user id is required")
	}
	if input.TourID == "" {
		return nil, errors.New("tour id is required")
	}
	if input.NodeKey == "" {
		return nil, errors.New("node key is required")
	}
	node := &TourNode{}
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO tour.tour_nodes (
			id, tour_id, room_id, node_key, position_x, position_y, position_z,
			rotation_x, rotation_y, rotation_z, thumbnail_url, sort_order, created_at, updated_at
		)
		SELECT $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,now(),now()
		WHERE EXISTS (
			SELECT 1
			FROM tour.tours t
			JOIN listing.properties p ON p.id = t.property_id
			WHERE t.id = $2 AND p.owner_user_id = $13
		)
		RETURNING id::text, tour_id::text, coalesce(room_id::text,''), node_key,
			position_x::float8, position_y::float8, position_z::float8,
			rotation_x::float8, rotation_y::float8, rotation_z::float8,
			coalesce(thumbnail_url,''), coalesce(sort_order,0), created_at, updated_at
	`, uuid.NewString(), input.TourID, nullableString(input.RoomID), input.NodeKey, input.PositionX, input.PositionY, input.PositionZ,
		input.RotationX, input.RotationY, input.RotationZ, nullableString(input.ThumbnailURL), input.SortOrder, input.OwnerUserID).Scan(
		&node.ID, &node.TourID, &node.RoomID, &node.NodeKey,
		&node.PositionX, &node.PositionY, &node.PositionZ,
		&node.RotationX, &node.RotationY, &node.RotationZ,
		&node.ThumbnailURL, &node.SortOrder, &node.CreatedAt, &node.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	_ = r.touchTour(ctx, input.TourID)
	return node, nil
}

func (r *PostgresWalkingRepository) UpdateOwnerTourNode(ctx context.Context, input UpdateTourNodeInput) (*TourNode, error) {
	if input.OwnerUserID == "" {
		return nil, errors.New("owner user id is required")
	}
	if input.TourID == "" || input.NodeID == "" {
		return nil, errors.New("tour id and node id are required")
	}
	node := &TourNode{}
	err := r.db.QueryRowContext(ctx, `
		UPDATE tour.tour_nodes n
		SET room_id = coalesce($4::uuid, n.room_id),
			node_key = coalesce($5::text, n.node_key),
			position_x = coalesce($6::numeric, n.position_x),
			position_y = coalesce($7::numeric, n.position_y),
			position_z = coalesce($8::numeric, n.position_z),
			rotation_x = coalesce($9::numeric, n.rotation_x),
			rotation_y = coalesce($10::numeric, n.rotation_y),
			rotation_z = coalesce($11::numeric, n.rotation_z),
			thumbnail_url = coalesce($12::text, n.thumbnail_url),
			sort_order = coalesce($13::int, n.sort_order),
			updated_at = now()
		WHERE n.tour_id = $1
			AND n.id = $2
			AND EXISTS (
				SELECT 1
				FROM tour.tours t
				JOIN listing.properties p ON p.id = t.property_id
				WHERE t.id = n.tour_id AND p.owner_user_id = $3
			)
		RETURNING n.id::text, n.tour_id::text, coalesce(n.room_id::text,''), n.node_key,
			n.position_x::float8, n.position_y::float8, n.position_z::float8,
			n.rotation_x::float8, n.rotation_y::float8, n.rotation_z::float8,
			coalesce(n.thumbnail_url,''), coalesce(n.sort_order,0), n.created_at, n.updated_at
	`, input.TourID, input.NodeID, input.OwnerUserID, stringPtrArg(input.RoomID), stringPtrArg(input.NodeKey),
		floatPtrArg(input.PositionX), floatPtrArg(input.PositionY), floatPtrArg(input.PositionZ),
		floatPtrArg(input.RotationX), floatPtrArg(input.RotationY), floatPtrArg(input.RotationZ),
		stringPtrArg(input.ThumbnailURL), intPtrArg(input.SortOrder)).Scan(
		&node.ID, &node.TourID, &node.RoomID, &node.NodeKey,
		&node.PositionX, &node.PositionY, &node.PositionZ,
		&node.RotationX, &node.RotationY, &node.RotationZ,
		&node.ThumbnailURL, &node.SortOrder, &node.CreatedAt, &node.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	_ = r.touchTour(ctx, input.TourID)
	return node, nil
}

func (r *PostgresWalkingRepository) DeleteOwnerTourNode(ctx context.Context, ownerUserID string, tourID string, nodeID string) error {
	if ownerUserID == "" {
		return errors.New("owner user id is required")
	}
	if tourID == "" || nodeID == "" {
		return errors.New("tour id and node id are required")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := ensureOwnedTour(ctx, tx, ownerUserID, tourID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM tour.tour_node_edges
		WHERE tour_id = $1 AND (from_node_id = $2 OR to_node_id = $2)
	`, tourID, nodeID); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `
		DELETE FROM tour.tour_nodes
		WHERE tour_id = $1 AND id = $2
	`, tourID, nodeID)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return sql.ErrNoRows
	}
	if _, err := tx.ExecContext(ctx, `UPDATE tour.tours SET updated_at = now() WHERE id = $1`, tourID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *PostgresWalkingRepository) CreateOwnerTourEdge(ctx context.Context, input CreateTourEdgeInput) (*TourEdge, error) {
	if input.OwnerUserID == "" {
		return nil, errors.New("owner user id is required")
	}
	if input.TourID == "" || input.FromNodeID == "" || input.ToNodeID == "" {
		return nil, errors.New("tour id, from node id, and to node id are required")
	}
	edgeType := input.EdgeType
	if edgeType == "" {
		edgeType = "walk"
	}
	edge := &TourEdge{}
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO tour.tour_node_edges (id, tour_id, from_node_id, to_node_id, edge_type, created_at)
		SELECT $1,$2,$3,$4,$5,now()
		WHERE EXISTS (
			SELECT 1
			FROM tour.tours t
			JOIN listing.properties p ON p.id = t.property_id
			WHERE t.id = $2 AND p.owner_user_id = $6
		)
		AND EXISTS (SELECT 1 FROM tour.tour_nodes WHERE id = $3 AND tour_id = $2)
		AND EXISTS (SELECT 1 FROM tour.tour_nodes WHERE id = $4 AND tour_id = $2)
		RETURNING id::text, tour_id::text, from_node_id::text, to_node_id::text, edge_type, created_at
	`, uuid.NewString(), input.TourID, input.FromNodeID, input.ToNodeID, edgeType, input.OwnerUserID).Scan(
		&edge.ID, &edge.TourID, &edge.FromNodeID, &edge.ToNodeID, &edge.EdgeType, &edge.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	_ = r.touchTour(ctx, input.TourID)
	return edge, nil
}

func (r *PostgresWalkingRepository) DeleteOwnerTourEdge(ctx context.Context, ownerUserID string, tourID string, edgeID string) error {
	if ownerUserID == "" {
		return errors.New("owner user id is required")
	}
	if tourID == "" || edgeID == "" {
		return errors.New("tour id and edge id are required")
	}
	result, err := r.db.ExecContext(ctx, `
		DELETE FROM tour.tour_node_edges e
		WHERE e.tour_id = $1
			AND e.id = $2
			AND EXISTS (
				SELECT 1
				FROM tour.tours t
				JOIN listing.properties p ON p.id = t.property_id
				WHERE t.id = e.tour_id AND p.owner_user_id = $3
			)
	`, tourID, edgeID, ownerUserID)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return sql.ErrNoRows
	}
	_ = r.touchTour(ctx, tourID)
	return nil
}

func (r *PostgresWalkingRepository) GenerateForReconstructionEvent(ctx context.Context, envelope events.Envelope) error {
	tourJobID, _ := envelope.Payload["tour_job_id"].(string)
	if tourJobID == "" {
		return nil
	}
	tour, err := r.findTour(ctx, tourJobID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}
	if err := r.saveWalkingGraph(ctx, tour); err != nil {
		return err
	}
	r.publish(ctx, events.WalkingPointsGeneratedV1, map[string]any{"tour_id": tour.TourID, "property_id": tour.PropertyID, "tour_job_id": tour.TourJobID})
	return nil
}

func (r *PostgresWalkingRepository) findTour(ctx context.Context, tourJobID string) (*TourForWalking, error) {
	tour := &TourForWalking{}
	err := r.db.QueryRowContext(ctx, `
		SELECT t.id::text, t.property_id::text, t.slug, coalesce(t.public_asset_base_url,''), j.id::text
		FROM tour.tour_jobs j
		JOIN tour.tours t ON t.property_id = j.property_id
		WHERE j.id = $1
	`, tourJobID).Scan(&tour.TourID, &tour.PropertyID, &tour.Slug, &tour.PublicAssetBaseURL, &tour.TourJobID)
	return tour, err
}

func (r *PostgresWalkingRepository) saveWalkingGraph(ctx context.Context, tour *TourForWalking) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM tour.tour_hotspots WHERE tour_id = $1`, tour.TourID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tour.tour_node_edges WHERE tour_id = $1`, tour.TourID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tour.tour_nodes WHERE tour_id = $1`, tour.TourID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tour.tour_rooms WHERE tour_id = $1`, tour.TourID); err != nil {
		return err
	}

	entranceRoomID := uuid.NewString()
	livingRoomID := uuid.NewString()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO tour.tour_rooms (id, tour_id, name, room_type, sort_order, created_at, updated_at)
		VALUES ($1,$2,'Entrance','entrance',1,now(),now()), ($3,$2,'Living Room','living_room',2,now(),now())
	`, entranceRoomID, tour.TourID, livingRoomID); err != nil {
		return fmt.Errorf("insert rooms: %w", err)
	}

	entranceNodeID := uuid.NewString()
	livingNodeID := uuid.NewString()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO tour.tour_nodes (
			id, tour_id, room_id, node_key, position_x, position_y, position_z, rotation_x, rotation_y, rotation_z, thumbnail_url, sort_order, created_at, updated_at
		)
		VALUES
			($1,$2,$3,'node_entrance',0,1.6,0,0,90,0,$4,1,now(),now()),
			($5,$2,$6,'node_living_1',2,1.6,1,0,120,0,$7,2,now(),now())
	`, entranceNodeID, tour.TourID, entranceRoomID, tour.PublicAssetBaseURL+"/thumbs/node_entrance.jpg", livingNodeID, livingRoomID, tour.PublicAssetBaseURL+"/thumbs/node_living_1.jpg"); err != nil {
		return fmt.Errorf("insert nodes: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO tour.tour_node_edges (id, tour_id, from_node_id, to_node_id, edge_type, created_at)
		VALUES ($1,$2,$3,$4,'walk',now())
	`, uuid.NewString(), tour.TourID, entranceNodeID, livingNodeID); err != nil {
		return fmt.Errorf("insert edge: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO tour.tour_hotspots (
			id, tour_id, node_id, label, description, hotspot_type, position_x, position_y, position_z, created_at, updated_at
		)
		VALUES ($1,$2,$3,'Natural light','Mock AI hotspot suggestion.','feature',1,1.5,0.5,now(),now())
	`, uuid.NewString(), tour.TourID, livingNodeID); err != nil {
		return fmt.Errorf("insert hotspot: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tour.tours
		SET start_node_id = $2,
			manifest_storage_path = $3,
			status = 'ai_metadata_processing',
			updated_at = now()
		WHERE id = $1
	`, tour.TourID, entranceNodeID, "public/tours/"+tour.Slug+"/manifest/tour_manifest.json"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tour.tour_jobs
		SET status = 'ai_metadata_processing', updated_at = now()
		WHERE id = $1
	`, tour.TourJobID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *PostgresWalkingRepository) publish(ctx context.Context, eventType string, payload map[string]any) {
	if r.outbox == nil {
		return
	}
	_ = r.outbox.Add(ctx, events.NewEnvelope(uuid.NewString(), eventType, "walking-point-service", payload))
}

func (r *PostgresWalkingRepository) listTourNodes(ctx context.Context, tourID string) ([]TourNode, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id::text, tour_id::text, coalesce(room_id::text,''), node_key,
			position_x::float8, position_y::float8, position_z::float8,
			rotation_x::float8, rotation_y::float8, rotation_z::float8,
			coalesce(thumbnail_url,''), coalesce(sort_order,0), created_at, updated_at
		FROM tour.tour_nodes
		WHERE tour_id = $1
		ORDER BY coalesce(sort_order, 0), created_at
	`, tourID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	nodes := []TourNode{}
	for rows.Next() {
		var node TourNode
		if err := rows.Scan(&node.ID, &node.TourID, &node.RoomID, &node.NodeKey,
			&node.PositionX, &node.PositionY, &node.PositionZ,
			&node.RotationX, &node.RotationY, &node.RotationZ,
			&node.ThumbnailURL, &node.SortOrder, &node.CreatedAt, &node.UpdatedAt); err != nil {
			return nil, err
		}
		nodes = append(nodes, node)
	}
	return nodes, rows.Err()
}

func (r *PostgresWalkingRepository) listTourEdges(ctx context.Context, tourID string) ([]TourEdge, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id::text, tour_id::text, from_node_id::text, to_node_id::text, edge_type, created_at
		FROM tour.tour_node_edges
		WHERE tour_id = $1
		ORDER BY created_at
	`, tourID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	edges := []TourEdge{}
	for rows.Next() {
		var edge TourEdge
		if err := rows.Scan(&edge.ID, &edge.TourID, &edge.FromNodeID, &edge.ToNodeID, &edge.EdgeType, &edge.CreatedAt); err != nil {
			return nil, err
		}
		edges = append(edges, edge)
	}
	return edges, rows.Err()
}

func (r *PostgresWalkingRepository) touchTour(ctx context.Context, tourID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE tour.tours SET updated_at = now() WHERE id = $1`, tourID)
	return err
}

func ensureOwnedTour(ctx context.Context, tx *sql.Tx, ownerUserID string, tourID string) error {
	var ownedTourID string
	return tx.QueryRowContext(ctx, `
		SELECT t.id::text
		FROM tour.tours t
		JOIN listing.properties p ON p.id = t.property_id
		WHERE t.id = $1 AND p.owner_user_id = $2
	`, tourID, ownerUserID).Scan(&ownedTourID)
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func stringPtrArg(value *string) any {
	if value == nil {
		return nil
	}
	if *value == "" {
		return nil
	}
	return *value
}

func floatPtrArg(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}

func intPtrArg(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}
