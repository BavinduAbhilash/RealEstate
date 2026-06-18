CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS owner_verifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    status TEXT NOT NULL,
    verification_type TEXT NOT NULL,
    submitted_at TIMESTAMPTZ,
    reviewed_by UUID,
    reviewed_at TIMESTAMPTZ,
    rejection_reason TEXT
);

CREATE TABLE IF NOT EXISTS property_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL,
    owner_user_id UUID NOT NULL,
    document_type TEXT NOT NULL,
    media_asset_id UUID NOT NULL,
    status TEXT NOT NULL,
    reviewed_by UUID,
    reviewed_at TIMESTAMPTZ,
    rejection_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS property_trust_scores (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID UNIQUE NOT NULL,
    phone_verified BOOLEAN NOT NULL DEFAULT false,
    email_verified BOOLEAN NOT NULL DEFAULT false,
    owner_identity_verified BOOLEAN NOT NULL DEFAULT false,
    documents_uploaded BOOLEAN NOT NULL DEFAULT false,
    location_verified BOOLEAN NOT NULL DEFAULT false,
    ai_tour_available BOOLEAN NOT NULL DEFAULT false,
    lawyer_reviewed BOOLEAN NOT NULL DEFAULT false,
    score INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_owner_verifications_user ON owner_verifications(user_id);
CREATE INDEX IF NOT EXISTS idx_property_documents_property ON property_documents(property_id);

