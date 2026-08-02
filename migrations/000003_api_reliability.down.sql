DROP INDEX IF EXISTS notification.idx_notification_event_outbox_claim;
ALTER TABLE notification.event_outbox
    DROP COLUMN IF EXISTS trace_id,
    DROP COLUMN IF EXISTS published_at,
    DROP COLUMN IF EXISTS locked_until,
    DROP COLUMN IF EXISTS locked_by;
DROP TABLE IF EXISTS notification.inbox_events;
DROP TABLE IF EXISTS api_gateway.service_auth_audit;
DROP TABLE IF EXISTS api_gateway.trusted_service_clients;
DROP TABLE IF EXISTS api_gateway.replay_protection;
DROP TABLE IF EXISTS api_gateway.idempotency_keys;
