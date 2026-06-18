CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE SCHEMA IF NOT EXISTS app_user;
CREATE SCHEMA IF NOT EXISTS listing;
CREATE SCHEMA IF NOT EXISTS media;
CREATE SCHEMA IF NOT EXISTS verification;
CREATE SCHEMA IF NOT EXISTS payment;
CREATE SCHEMA IF NOT EXISTS tour;
CREATE SCHEMA IF NOT EXISTS reconstruction;
CREATE SCHEMA IF NOT EXISTS ai;
CREATE SCHEMA IF NOT EXISTS lead;
CREATE SCHEMA IF NOT EXISTS analytics;
CREATE SCHEMA IF NOT EXISTS admin;
CREATE SCHEMA IF NOT EXISTS notification;

CREATE TABLE IF NOT EXISTS app_user.users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    auth_provider TEXT NOT NULL DEFAULT 'mock',
    provider_uid TEXT UNIQUE NOT NULL,
    email TEXT,
    phone TEXT,
    display_name TEXT,
    status TEXT NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS app_user.roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code TEXT UNIQUE NOT NULL,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS app_user.user_roles (
    user_id UUID NOT NULL REFERENCES app_user.users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES app_user.roles(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE IF NOT EXISTS app_user.owner_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID UNIQUE NOT NULL REFERENCES app_user.users(id) ON DELETE CASCADE,
    full_name TEXT,
    preferred_language TEXT DEFAULT 'en',
    verification_status TEXT DEFAULT 'not_started',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS app_user.buyer_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID UNIQUE NOT NULL REFERENCES app_user.users(id) ON DELETE CASCADE,
    preferred_locations JSONB DEFAULT '[]'::jsonb,
    budget_min_lkr NUMERIC,
    budget_max_lkr NUMERIC,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO app_user.roles (code, name) VALUES
    ('OWNER', 'Owner'),
    ('BUYER', 'Buyer'),
    ('ADMIN', 'Admin'),
    ('SUPER_ADMIN', 'Super Admin'),
    ('AGENT', 'Agent'),
    ('PHOTOGRAPHER', 'Photographer'),
    ('LEGAL_REVIEWER', 'Legal Reviewer')
ON CONFLICT (code) DO NOTHING;

CREATE TABLE IF NOT EXISTS listing.properties (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id UUID NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    property_type TEXT NOT NULL,
    sale_or_rent TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'draft',
    price_lkr NUMERIC,
    bedrooms INT,
    bathrooms INT,
    floor_area_sqft NUMERIC,
    land_size_perches NUMERIC,
    floors INT,
    parking_spaces INT,
    furnished_status TEXT,
    ai_tour_available BOOLEAN DEFAULT false,
    featured BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS listing.property_translations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL REFERENCES listing.properties(id) ON DELETE CASCADE,
    language_code TEXT NOT NULL,
    title TEXT,
    description TEXT,
    ai_generated BOOLEAN DEFAULT false,
    reviewed_by_owner BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (property_id, language_code)
);

CREATE TABLE IF NOT EXISTS listing.property_locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID UNIQUE NOT NULL REFERENCES listing.properties(id) ON DELETE CASCADE,
    country TEXT DEFAULT 'Sri Lanka',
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
    exact_location_reveal_policy TEXT DEFAULT 'owner_approval',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS listing.property_features (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL REFERENCES listing.properties(id) ON DELETE CASCADE,
    feature_key TEXT NOT NULL,
    feature_value TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS media.media_assets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id UUID NOT NULL,
    property_id UUID,
    media_type TEXT NOT NULL,
    purpose TEXT NOT NULL,
    storage_bucket TEXT NOT NULL,
    storage_path TEXT NOT NULL,
    public_url TEXT,
    content_type TEXT,
    size_bytes BIGINT,
    checksum TEXT,
    status TEXT NOT NULL DEFAULT 'pending',
    visibility TEXT NOT NULL DEFAULT 'private',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS media.upload_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    property_id UUID,
    media_type TEXT NOT NULL,
    purpose TEXT NOT NULL,
    storage_path TEXT NOT NULL,
    upload_status TEXT NOT NULL DEFAULT 'created',
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS verification.owner_verifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    verification_type TEXT NOT NULL,
    submitted_at TIMESTAMPTZ,
    reviewed_by UUID,
    reviewed_at TIMESTAMPTZ,
    rejection_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS verification.property_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL,
    owner_user_id UUID NOT NULL,
    document_type TEXT NOT NULL,
    media_asset_id UUID NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    reviewed_by UUID,
    reviewed_at TIMESTAMPTZ,
    rejection_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS verification.property_trust_scores (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID UNIQUE NOT NULL,
    phone_verified BOOLEAN DEFAULT false,
    email_verified BOOLEAN DEFAULT false,
    owner_identity_verified BOOLEAN DEFAULT false,
    documents_uploaded BOOLEAN DEFAULT false,
    location_verified BOOLEAN DEFAULT false,
    ai_tour_available BOOLEAN DEFAULT false,
    lawyer_reviewed BOOLEAN DEFAULT false,
    score INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS payment.payment_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    property_id UUID,
    purpose TEXT NOT NULL,
    amount NUMERIC NOT NULL,
    currency TEXT NOT NULL DEFAULT 'LKR',
    status TEXT NOT NULL DEFAULT 'payment_pending',
    provider TEXT NOT NULL DEFAULT 'mock',
    provider_order_id TEXT,
    metadata JSONB DEFAULT '{}'::jsonb,
    idempotency_key TEXT UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS payment.payment_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_order_id UUID NOT NULL REFERENCES payment.payment_orders(id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    provider_payment_id TEXT,
    amount NUMERIC NOT NULL,
    currency TEXT NOT NULL DEFAULT 'LKR',
    status TEXT NOT NULL,
    raw_provider_response JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS payment.payment_webhook_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider TEXT NOT NULL,
    event_type TEXT,
    provider_event_id TEXT,
    raw_payload JSONB NOT NULL,
    signature TEXT,
    processed BOOLEAN DEFAULT false,
    processed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (provider, provider_event_id)
);

CREATE TABLE IF NOT EXISTS payment.invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    invoice_number TEXT UNIQUE NOT NULL,
    status TEXT NOT NULL DEFAULT 'draft',
    total_amount NUMERIC NOT NULL,
    currency TEXT NOT NULL DEFAULT 'LKR',
    issued_at TIMESTAMPTZ,
    paid_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS payment.invoice_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id UUID NOT NULL REFERENCES payment.invoices(id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    quantity INT NOT NULL DEFAULT 1,
    unit_amount NUMERIC NOT NULL,
    total_amount NUMERIC NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS payment.refunds (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_order_id UUID NOT NULL REFERENCES payment.payment_orders(id) ON DELETE CASCADE,
    amount NUMERIC NOT NULL,
    currency TEXT NOT NULL DEFAULT 'LKR',
    reason TEXT,
    status TEXT NOT NULL DEFAULT 'refund_pending',
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS payment.seller_credits (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    amount NUMERIC NOT NULL,
    currency TEXT NOT NULL DEFAULT 'LKR',
    reason TEXT,
    status TEXT NOT NULL DEFAULT 'active',
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS tour.tours (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID UNIQUE NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    status TEXT NOT NULL DEFAULT 'draft',
    start_node_id UUID,
    manifest_storage_path TEXT,
    public_asset_base_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS tour.tour_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL,
    video_media_asset_id UUID NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    quality_score NUMERIC,
    failure_reason TEXT,
    payment_order_id UUID,
    created_by UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS tour.tour_assets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tour_id UUID NOT NULL REFERENCES tour.tours(id) ON DELETE CASCADE,
    asset_type TEXT NOT NULL,
    storage_bucket TEXT NOT NULL,
    storage_path TEXT NOT NULL,
    public_url TEXT,
    format TEXT,
    size_bytes BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS tour.tour_rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tour_id UUID NOT NULL REFERENCES tour.tours(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    room_type TEXT,
    sort_order INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS tour.tour_nodes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tour_id UUID NOT NULL REFERENCES tour.tours(id) ON DELETE CASCADE,
    room_id UUID REFERENCES tour.tour_rooms(id) ON DELETE SET NULL,
    node_key TEXT NOT NULL,
    position_x NUMERIC NOT NULL,
    position_y NUMERIC NOT NULL,
    position_z NUMERIC NOT NULL,
    rotation_x NUMERIC DEFAULT 0,
    rotation_y NUMERIC DEFAULT 0,
    rotation_z NUMERIC DEFAULT 0,
    thumbnail_url TEXT,
    sort_order INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS tour.tour_node_edges (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tour_id UUID NOT NULL REFERENCES tour.tours(id) ON DELETE CASCADE,
    from_node_id UUID NOT NULL REFERENCES tour.tour_nodes(id) ON DELETE CASCADE,
    to_node_id UUID NOT NULL REFERENCES tour.tour_nodes(id) ON DELETE CASCADE,
    edge_type TEXT NOT NULL DEFAULT 'walk',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tour_id, from_node_id, to_node_id)
);

CREATE TABLE IF NOT EXISTS tour.tour_hotspots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tour_id UUID NOT NULL REFERENCES tour.tours(id) ON DELETE CASCADE,
    node_id UUID REFERENCES tour.tour_nodes(id) ON DELETE SET NULL,
    label TEXT NOT NULL,
    description TEXT,
    hotspot_type TEXT NOT NULL,
    position_x NUMERIC,
    position_y NUMERIC,
    position_z NUMERIC,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS reconstruction.provider_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tour_job_id UUID NOT NULL,
    provider_name TEXT NOT NULL,
    provider_job_id TEXT,
    status TEXT NOT NULL,
    request_payload JSONB DEFAULT '{}'::jsonb,
    response_payload JSONB DEFAULT '{}'::jsonb,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS ai.ai_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID,
    tour_id UUID,
    job_type TEXT NOT NULL,
    provider_name TEXT NOT NULL,
    status TEXT NOT NULL,
    input_payload JSONB DEFAULT '{}'::jsonb,
    output_payload JSONB DEFAULT '{}'::jsonb,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS ai.generated_metadata (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL,
    tour_id UUID,
    metadata_type TEXT NOT NULL,
    language_code TEXT,
    content JSONB NOT NULL,
    reviewed BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS lead.leads (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL,
    buyer_user_id UUID,
    owner_user_id UUID NOT NULL,
    visitor_id TEXT,
    name TEXT,
    email TEXT,
    phone TEXT,
    message TEXT,
    source TEXT DEFAULT 'property_page',
    status TEXT NOT NULL DEFAULT 'new',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS lead.lead_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    lead_id UUID NOT NULL REFERENCES lead.leads(id) ON DELETE CASCADE,
    sender_user_id UUID,
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS analytics.events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID,
    tour_id UUID,
    user_id UUID,
    anonymous_id TEXT,
    event_type TEXT NOT NULL,
    event_payload JSONB DEFAULT '{}'::jsonb,
    ip_hash TEXT,
    user_agent TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS analytics.daily_property_stats (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL,
    date DATE NOT NULL,
    views INT DEFAULT 0,
    tour_opens INT DEFAULT 0,
    leads INT DEFAULT 0,
    saves INT DEFAULT 0,
    unique_visitors INT DEFAULT 0,
    UNIQUE (property_id, date)
);

CREATE TABLE IF NOT EXISTS admin.admin_reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_type TEXT NOT NULL,
    entity_id UUID NOT NULL,
    status TEXT NOT NULL,
    reviewed_by UUID,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    reviewed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS admin.audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_user_id UUID,
    action TEXT NOT NULL,
    entity_type TEXT,
    entity_id UUID,
    ip_address TEXT,
    user_agent TEXT,
    metadata JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS notification.outbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_event_id UUID UNIQUE,
    user_id UUID,
    channel TEXT NOT NULL,
    template_key TEXT NOT NULL,
    payload JSONB NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    attempts INT NOT NULL DEFAULT 0,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    sent_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS notification.event_outbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID UNIQUE NOT NULL,
    event_type TEXT NOT NULL,
    producer TEXT NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL DEFAULT 'pending',
    attempts INT NOT NULL DEFAULT 0,
    last_error TEXT,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    available_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_listing_properties_status ON listing.properties(status);
CREATE INDEX IF NOT EXISTS idx_listing_properties_type ON listing.properties(property_type);
CREATE INDEX IF NOT EXISTS idx_listing_properties_price ON listing.properties(price_lkr);
CREATE INDEX IF NOT EXISTS idx_listing_properties_owner ON listing.properties(owner_user_id);
CREATE INDEX IF NOT EXISTS idx_listing_locations_public ON listing.property_locations(district, city, area);
CREATE INDEX IF NOT EXISTS idx_tour_jobs_status ON tour.tour_jobs(status);
CREATE UNIQUE INDEX IF NOT EXISTS idx_reconstruction_provider_jobs_provider_id ON reconstruction.provider_jobs(provider_name, provider_job_id);
CREATE INDEX IF NOT EXISTS idx_payment_orders_status ON payment.payment_orders(status);
CREATE INDEX IF NOT EXISTS idx_payment_webhook_provider_event ON payment.payment_webhook_events(provider, provider_event_id);
CREATE INDEX IF NOT EXISTS idx_leads_owner ON lead.leads(owner_user_id);
CREATE INDEX IF NOT EXISTS idx_analytics_stats_property_date ON analytics.daily_property_stats(property_id, date);
CREATE INDEX IF NOT EXISTS idx_notification_outbox_status ON notification.outbox(status);
CREATE INDEX IF NOT EXISTS idx_notification_outbox_source_event ON notification.outbox(source_event_id);
CREATE INDEX IF NOT EXISTS idx_notification_event_outbox_status ON notification.event_outbox(status);
CREATE INDEX IF NOT EXISTS idx_notification_event_outbox_available ON notification.event_outbox(status, available_at);
