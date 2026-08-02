CREATE INDEX IF NOT EXISTS idx_listing_published_feed
    ON listing.properties (published_at DESC, id DESC)
    INCLUDE (slug, title, property_type, sale_or_rent, price_lkr, bedrooms, bathrooms, featured)
    WHERE status = 'published';

CREATE INDEX IF NOT EXISTS idx_listing_owner_updated
    ON listing.properties (owner_user_id, updated_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_listing_public_location_lookup
    ON listing.property_locations (district, city, area, property_id);

CREATE INDEX IF NOT EXISTS idx_tour_jobs_worker_claim
    ON tour.tour_jobs (created_at, id)
    WHERE status IN ('pending', 'quality_pending', 'reconstruction_pending');

CREATE INDEX IF NOT EXISTS idx_tour_jobs_owner_status
    ON tour.tour_jobs (created_by, status, updated_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_tours_public_slug
    ON tour.tours (slug)
    INCLUDE (property_id, manifest_storage_path, public_asset_base_url, published_at)
    WHERE status = 'published';

CREATE INDEX IF NOT EXISTS idx_payment_orders_user_created
    ON payment.payment_orders (user_id, created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_payment_orders_pending
    ON payment.payment_orders (updated_at, id)
    WHERE status IN ('payment_pending', 'checkout_created', 'processing');

CREATE INDEX IF NOT EXISTS idx_payment_transactions_order_created
    ON payment.payment_transactions (payment_order_id, created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_leads_owner_status_created
    ON lead.leads (owner_user_id, status, created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_leads_property_created
    ON lead.leads (property_id, created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS brin_analytics_events_created
    ON analytics.events USING BRIN (created_at);

CREATE INDEX IF NOT EXISTS idx_analytics_events_property_type_created
    ON analytics.events (property_id, event_type, created_at DESC)
    WHERE property_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS brin_admin_audit_logs_created
    ON admin.audit_logs USING BRIN (created_at);

CREATE INDEX IF NOT EXISTS idx_admin_audit_entity_created
    ON admin.audit_logs (entity_type, entity_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_notification_delivery_claim
    ON notification.outbox (created_at, id)
    WHERE status = 'pending';
