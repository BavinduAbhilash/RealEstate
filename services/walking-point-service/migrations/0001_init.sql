CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS walking_point_sets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tour_id UUID NOT NULL,
    tour_job_id UUID NOT NULL,
    source TEXT NOT NULL,
    status TEXT NOT NULL,
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS walking_points (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    point_set_id UUID NOT NULL REFERENCES walking_point_sets(id) ON DELETE CASCADE,
    node_key TEXT NOT NULL,
    room_label TEXT,
    position_x NUMERIC NOT NULL,
    position_y NUMERIC NOT NULL,
    position_z NUMERIC NOT NULL,
    rotation_x NUMERIC NOT NULL DEFAULT 0,
    rotation_y NUMERIC NOT NULL DEFAULT 0,
    rotation_z NUMERIC NOT NULL DEFAULT 0,
    sort_order INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (point_set_id, node_key)
);

CREATE TABLE IF NOT EXISTS walking_point_edges (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    point_set_id UUID NOT NULL REFERENCES walking_point_sets(id) ON DELETE CASCADE,
    from_point_id UUID NOT NULL REFERENCES walking_points(id) ON DELETE CASCADE,
    to_point_id UUID NOT NULL REFERENCES walking_points(id) ON DELETE CASCADE,
    edge_type TEXT NOT NULL DEFAULT 'walk',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (point_set_id, from_point_id, to_point_id)
);

CREATE INDEX IF NOT EXISTS idx_walking_point_sets_tour ON walking_point_sets(tour_id);
CREATE INDEX IF NOT EXISTS idx_walking_point_sets_status ON walking_point_sets(status);

