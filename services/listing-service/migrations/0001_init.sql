CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS properties (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id UUID NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    property_type TEXT NOT NULL,
    sale_or_rent TEXT NOT NULL,
    status TEXT NOT NULL,
    price_lkr NUMERIC,
    bedrooms INT,
    bathrooms INT,
    floor_area_sqft NUMERIC,
    land_size_perches NUMERIC,
    floors INT,
    year_built INT,
    parking_spaces INT,
    furnished_status TEXT,
    ai_tour_available BOOLEAN NOT NULL DEFAULT false,
    verification_badge TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS property_translations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    language_code TEXT NOT NULL,
    title TEXT,
    description TEXT,
    ai_generated BOOLEAN NOT NULL DEFAULT false,
    reviewed_by_owner BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (property_id, language_code)
);

CREATE TABLE IF NOT EXISTS property_locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID UNIQUE NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    country TEXT NOT NULL DEFAULT 'Sri Lanka',
    province TEXT,
    district TEXT,
    city TEXT,
    area TEXT,
    address_private TEXT,
    latitude_private NUMERIC,
    longitude_private NUMERIC,
    latitude_public NUMERIC,
    longitude_public NUMERIC,
    location_privacy TEXT NOT NULL DEFAULT 'approximate',
    exact_location_reveal_policy TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS property_features (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    feature_key TEXT NOT NULL,
    feature_value TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS saved_properties (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, property_id)
);

CREATE INDEX IF NOT EXISTS idx_properties_owner ON properties(owner_user_id);
CREATE INDEX IF NOT EXISTS idx_properties_status ON properties(status);
CREATE INDEX IF NOT EXISTS idx_properties_type_price ON properties(property_type, price_lkr);
CREATE INDEX IF NOT EXISTS idx_property_locations_public ON property_locations(district, city, area);

