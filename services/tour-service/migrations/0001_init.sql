CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS tours (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID UNIQUE NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    status TEXT NOT NULL,
    start_node_id UUID,
    manifest_storage_path TEXT,
    public_asset_base_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS tour_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL,
    video_media_asset_id UUID NOT NULL,
    status TEXT NOT NULL,
    quality_score NUMERIC,
    failure_reason TEXT,
    payment_order_id UUID,
    created_by UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS tour_assets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tour_id UUID NOT NULL REFERENCES tours(id) ON DELETE CASCADE,
    asset_type TEXT NOT NULL,
    storage_bucket TEXT NOT NULL,
    storage_path TEXT NOT NULL,
    public_url TEXT,
    format TEXT,
    size_bytes BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS tour_rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tour_id UUID NOT NULL REFERENCES tours(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    room_type TEXT,
    sort_order INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS tour_nodes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tour_id UUID NOT NULL REFERENCES tours(id) ON DELETE CASCADE,
    room_id UUID REFERENCES tour_rooms(id) ON DELETE SET NULL,
    node_key TEXT NOT NULL,
    position_x NUMERIC NOT NULL,
    position_y NUMERIC NOT NULL,
    position_z NUMERIC NOT NULL,
    rotation_x NUMERIC NOT NULL DEFAULT 0,
    rotation_y NUMERIC NOT NULL DEFAULT 0,
    rotation_z NUMERIC NOT NULL DEFAULT 0,
    thumbnail_url TEXT,
    sort_order INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tour_id, node_key)
);

CREATE TABLE IF NOT EXISTS tour_node_edges (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tour_id UUID NOT NULL REFERENCES tours(id) ON DELETE CASCADE,
    from_node_id UUID NOT NULL REFERENCES tour_nodes(id) ON DELETE CASCADE,
    to_node_id UUID NOT NULL REFERENCES tour_nodes(id) ON DELETE CASCADE,
    edge_type TEXT NOT NULL DEFAULT 'walk',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tour_id, from_node_id, to_node_id)
);

CREATE TABLE IF NOT EXISTS tour_hotspots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tour_id UUID NOT NULL REFERENCES tours(id) ON DELETE CASCADE,
    node_id UUID REFERENCES tour_nodes(id) ON DELETE SET NULL,
    label TEXT NOT NULL,
    description TEXT,
    hotspot_type TEXT NOT NULL,
    position_x NUMERIC,
    position_y NUMERIC,
    position_z NUMERIC,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_tour_jobs_property ON tour_jobs(property_id);
CREATE INDEX IF NOT EXISTS idx_tour_jobs_status ON tour_jobs(status);

