CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID,
    tour_id UUID,
    user_id UUID,
    anonymous_id TEXT,
    event_type TEXT NOT NULL,
    event_payload JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS daily_property_stats (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL,
    date DATE NOT NULL,
    views INT NOT NULL DEFAULT 0,
    tour_opens INT NOT NULL DEFAULT 0,
    leads INT NOT NULL DEFAULT 0,
    saves INT NOT NULL DEFAULT 0,
    unique_visitors INT NOT NULL DEFAULT 0,
    UNIQUE (property_id, date)
);

CREATE INDEX IF NOT EXISTS idx_analytics_events_property ON events(property_id);
CREATE INDEX IF NOT EXISTS idx_analytics_events_type_time ON events(event_type, created_at);

