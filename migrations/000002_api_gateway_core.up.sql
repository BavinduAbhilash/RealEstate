CREATE SCHEMA IF NOT EXISTS api_gateway;

CREATE TABLE IF NOT EXISTS api_gateway.rate_limit_policies (
    record_sequence BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    policy_code TEXT NOT NULL UNIQUE,
    traffic_class TEXT NOT NULL UNIQUE,
    requests_per_window INTEGER NOT NULL CHECK (requests_per_window > 0),
    window_seconds INTEGER NOT NULL CHECK (window_seconds > 0),
    burst_requests INTEGER NOT NULL CHECK (burst_requests > 0),
    max_concurrency INTEGER NOT NULL CHECK (max_concurrency > 0),
    timeout_ms INTEGER NOT NULL CHECK (timeout_ms > 0),
    max_body_bytes BIGINT NOT NULL CHECK (max_body_bytes >= 0),
    enabled BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO api_gateway.rate_limit_policies (
    policy_code, traffic_class, requests_per_window, window_seconds,
    burst_requests, max_concurrency, timeout_ms, max_body_bytes
) VALUES
    ('health-v1', 'health', 6000, 60, 200, 1000, 1000, 0),
    ('public-read-v1', 'public-read', 600, 60, 100, 500, 3000, 0),
    ('public-write-v1', 'public-write', 30, 60, 10, 100, 5000, 1048576),
    ('owner-read-v1', 'owner-read', 1200, 60, 100, 300, 3000, 0),
    ('owner-write-v1', 'owner-write', 240, 60, 40, 150, 5000, 1048576),
    ('compute-v1', 'compute', 12, 60, 4, 25, 10000, 1048576),
    ('payment-v1', 'payment', 60, 60, 10, 50, 10000, 1048576),
    ('webhook-v1', 'webhook', 1200, 60, 200, 300, 10000, 1048576),
    ('admin-read-v1', 'admin-read', 1200, 60, 100, 200, 3000, 0),
    ('admin-write-v1', 'admin-write', 240, 60, 40, 100, 5000, 1048576)
ON CONFLICT (policy_code) DO NOTHING;

CREATE TABLE IF NOT EXISTS api_gateway.request_logs (
    record_sequence BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    request_log_id UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    request_id TEXT NOT NULL UNIQUE,
    trace_id TEXT,
    route_name TEXT NOT NULL,
    route_template TEXT NOT NULL,
    method TEXT NOT NULL CHECK (method IN ('GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS')),
    owner_service TEXT NOT NULL,
    traffic_class TEXT NOT NULL,
    auth_mode TEXT NOT NULL,
    actor_user_id UUID,
    source_ip_hash TEXT,
    user_agent_hash TEXT,
    request_size_bytes BIGINT CHECK (request_size_bytes IS NULL OR request_size_bytes >= 0),
    response_size_bytes BIGINT CHECK (response_size_bytes IS NULL OR response_size_bytes >= 0),
    status_code INTEGER CHECK (status_code IS NULL OR status_code BETWEEN 100 AND 599),
    latency_ms INTEGER CHECK (latency_ms IS NULL OR latency_ms >= 0),
    error_code TEXT,
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (completed_at IS NULL OR completed_at >= started_at)
);

CREATE INDEX IF NOT EXISTS brin_api_gateway_request_logs_created
    ON api_gateway.request_logs USING BRIN (created_at);
CREATE INDEX IF NOT EXISTS idx_api_gateway_request_logs_route
    ON api_gateway.request_logs (route_name, status_code, created_at DESC, record_sequence);
CREATE INDEX IF NOT EXISTS idx_api_gateway_request_logs_actor
    ON api_gateway.request_logs (actor_user_id, created_at DESC, record_sequence)
    WHERE actor_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_api_gateway_request_logs_errors
    ON api_gateway.request_logs (error_code, created_at DESC, record_sequence)
    WHERE error_code IS NOT NULL;
