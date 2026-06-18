CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS provider_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tour_job_id UUID NOT NULL,
    provider_name TEXT NOT NULL,
    provider_job_id TEXT,
    status TEXT NOT NULL,
    request_payload JSONB,
    response_payload JSONB,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS asset_imports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_job_id UUID NOT NULL REFERENCES provider_jobs(id) ON DELETE CASCADE,
    source_url TEXT,
    destination_storage_path TEXT,
    asset_type TEXT,
    status TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_reconstruction_provider_jobs_tour_job ON provider_jobs(tour_job_id);
CREATE INDEX IF NOT EXISTS idx_reconstruction_provider_jobs_status ON provider_jobs(status);

