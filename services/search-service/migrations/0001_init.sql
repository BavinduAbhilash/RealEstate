CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS listing_search_index (
    property_id UUID PRIMARY KEY,
    slug TEXT UNIQUE NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    property_type TEXT NOT NULL,
    sale_or_rent TEXT NOT NULL,
    status TEXT NOT NULL,
    price_lkr NUMERIC,
    bedrooms INT,
    bathrooms INT,
    land_size_perches NUMERIC,
    district TEXT,
    city TEXT,
    area TEXT,
    latitude_public NUMERIC,
    longitude_public NUMERIC,
    ai_tour_available BOOLEAN NOT NULL DEFAULT false,
    search_document TSVECTOR,
    source_updated_at TIMESTAMPTZ,
    indexed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_search_published ON listing_search_index(status) WHERE status = 'published';
CREATE INDEX IF NOT EXISTS idx_search_filters ON listing_search_index(property_type, sale_or_rent, price_lkr);
CREATE INDEX IF NOT EXISTS idx_search_document ON listing_search_index USING GIN(search_document);

