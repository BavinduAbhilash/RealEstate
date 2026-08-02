CREATE TABLE IF NOT EXISTS api_gateway.idempotency_keys (
    record_sequence BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    idempotency_key_id UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    idempotency_scope TEXT NOT NULL,
    idempotency_key_hash TEXT NOT NULL,
    actor_user_id UUID,
    request_hash TEXT NOT NULL,
    response_status INTEGER CHECK (response_status IS NULL OR response_status BETWEEN 100 AND 599),
    response_body JSONB,
    state TEXT NOT NULL DEFAULT 'in_progress'
        CHECK (state IN ('in_progress', 'completed', 'failed', 'expired')),
    locked_until TIMESTAMPTZ,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (idempotency_scope, idempotency_key_hash),
    CHECK (expires_at > created_at)
);

CREATE INDEX IF NOT EXISTS idx_api_gateway_idempotency_expiry
    ON api_gateway.idempotency_keys (expires_at, record_sequence);
CREATE INDEX IF NOT EXISTS idx_api_gateway_idempotency_actor
    ON api_gateway.idempotency_keys (actor_user_id, created_at DESC)
    WHERE actor_user_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS api_gateway.replay_protection (
    record_sequence BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    replay_hash TEXT NOT NULL,
    replay_scope TEXT NOT NULL,
    request_id TEXT,
    first_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    CHECK (expires_at > first_seen_at),
    UNIQUE (replay_scope, replay_hash)
);

CREATE INDEX IF NOT EXISTS idx_api_gateway_replay_expiry
    ON api_gateway.replay_protection (expires_at, record_sequence);

CREATE TABLE IF NOT EXISTS api_gateway.trusted_service_clients (
    record_sequence BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    service_client_id UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    client_service_name TEXT NOT NULL,
    environment TEXT NOT NULL,
    auth_scheme TEXT NOT NULL CHECK (auth_scheme IN ('mtls_jwt', 'mtls_hmac', 'jwt', 'hmac', 'mtls_only')),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'rotating', 'disabled', 'revoked', 'expired')),
    allowed_audiences TEXT[] NOT NULL DEFAULT '{}',
    allowed_scopes TEXT[] NOT NULL DEFAULT '{}',
    public_key_kid TEXT,
    certificate_fingerprint_sha256 TEXT,
    secret_manager_ref TEXT,
    replay_window_seconds INTEGER NOT NULL DEFAULT 300 CHECK (replay_window_seconds > 0),
    rate_limit_per_minute INTEGER CHECK (rate_limit_per_minute IS NULL OR rate_limit_per_minute > 0),
    valid_from TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (expires_at IS NULL OR expires_at > valid_from),
    CHECK (public_key_kid IS NOT NULL OR certificate_fingerprint_sha256 IS NOT NULL OR secret_manager_ref IS NOT NULL)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_api_gateway_trusted_client_name
    ON api_gateway.trusted_service_clients (client_service_name, environment)
    WHERE status IN ('active', 'rotating');

CREATE TABLE IF NOT EXISTS api_gateway.service_auth_audit (
    record_sequence BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    service_auth_audit_id UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    service_client_id UUID,
    client_service_name TEXT NOT NULL,
    request_id TEXT NOT NULL,
    endpoint_method TEXT,
    route_name TEXT,
    route_template TEXT,
    auth_scheme TEXT,
    decision TEXT NOT NULL CHECK (decision IN ('allowed', 'denied', 'expired', 'replayed', 'invalid')),
    reason_code TEXT,
    credential_fingerprint_hash TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS brin_api_gateway_service_auth_audit_created
    ON api_gateway.service_auth_audit USING BRIN (created_at);
CREATE INDEX IF NOT EXISTS idx_api_gateway_service_auth_denials
    ON api_gateway.service_auth_audit (client_service_name, decision, created_at DESC)
    WHERE decision <> 'allowed';

CREATE TABLE IF NOT EXISTS notification.inbox_events (
    record_sequence BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    inbox_event_id UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL,
    consumer_name TEXT NOT NULL,
    event_type TEXT NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL DEFAULT 'processing'
        CHECK (status IN ('processing', 'processed', 'failed', 'dead_letter')),
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    last_error TEXT,
    received_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at TIMESTAMPTZ,
    UNIQUE (consumer_name, event_id)
);

CREATE INDEX IF NOT EXISTS idx_notification_inbox_processing
    ON notification.inbox_events (status, received_at, record_sequence)
    WHERE status IN ('processing', 'failed');

ALTER TABLE notification.event_outbox
    ADD COLUMN IF NOT EXISTS locked_by TEXT,
    ADD COLUMN IF NOT EXISTS locked_until TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS published_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS trace_id TEXT;

CREATE INDEX IF NOT EXISTS idx_notification_event_outbox_claim
    ON notification.event_outbox (available_at, occurred_at, id)
    WHERE status = 'pending';
