-- 008_create_conversion_tables.sql

CREATE TABLE IF NOT EXISTS conversion_providers (
    id VARCHAR(255) PRIMARY KEY,
    code VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    supported BOOLEAN NOT NULL DEFAULT TRUE,
    max_rate_age_seconds BIGINT NOT NULL DEFAULT 300 CHECK (max_rate_age_seconds > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS platform_conversion_preferences (
    position INT PRIMARY KEY CHECK (position > 0),
    provider_code VARCHAR(100) NOT NULL UNIQUE REFERENCES conversion_providers(code)
);

CREATE TABLE IF NOT EXISTS domain_conversion_preferences (
    domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    position INT NOT NULL CHECK (position > 0),
    provider_code VARCHAR(100) NOT NULL REFERENCES conversion_providers(code),
    PRIMARY KEY (domain_id, position),
    UNIQUE (domain_id, provider_code)
);

CREATE TABLE IF NOT EXISTS conversions (
    id VARCHAR(255) PRIMARY KEY,
    creator_id VARCHAR(255) NOT NULL REFERENCES creators(id),
    source_type VARCHAR(50) NOT NULL CHECK (source_type IN ('value_unit', 'custom_value')),
    source_id VARCHAR(255) NOT NULL,
    source_code VARCHAR(100) NOT NULL,
    source_amount NUMERIC NOT NULL CHECK (source_amount > 0),
    destination_type VARCHAR(50) NOT NULL CHECK (destination_type IN ('value_unit', 'custom_value')),
    destination_id VARCHAR(255) NOT NULL,
    destination_code VARCHAR(100) NOT NULL,
    destination_amount NUMERIC,
    source_backing_value_unit_id VARCHAR(255),
    source_backing_amount NUMERIC,
    dest_backing_value_unit_id VARCHAR(255),
    dest_backing_amount NUMERIC,
    domain_context_id VARCHAR(255) REFERENCES domains(id),
    captured_preferences JSONB NOT NULL DEFAULT '[]'::jsonb,
    provider_used VARCHAR(100) NOT NULL DEFAULT '',
    applied_rate NUMERIC,
    provider_rate_timestamp TIMESTAMPTZ,
    status VARCHAR(50) NOT NULL CHECK (status IN ('succeeded', 'failed')),
    failure_reason TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS conversion_provider_trials (
    id VARCHAR(255) PRIMARY KEY,
    conversion_id VARCHAR(255) NOT NULL REFERENCES conversions(id),
    provider_code VARCHAR(100) NOT NULL,
    preference_order INT NOT NULL CHECK (preference_order > 0),
    outcome VARCHAR(50) NOT NULL CHECK (outcome IN ('succeeded', 'failed')),
    failure_reason TEXT NOT NULL DEFAULT '',
    returned_rate NUMERIC,
    provider_rate_timestamp TIMESTAMPTZ,
    response_metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    trial_timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE OR REPLACE FUNCTION reject_conversion_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'conversions and provider trials are immutable and cannot be modified or deleted';
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_conversions_immutable ON conversions;
CREATE TRIGGER trg_conversions_immutable
BEFORE UPDATE OR DELETE ON conversions
FOR EACH ROW EXECUTE FUNCTION reject_conversion_mutation();

DROP TRIGGER IF EXISTS trg_conversion_trials_immutable ON conversion_provider_trials;
CREATE TRIGGER trg_conversion_trials_immutable
BEFORE UPDATE OR DELETE ON conversion_provider_trials
FOR EACH ROW EXECUTE FUNCTION reject_conversion_mutation();

CREATE INDEX IF NOT EXISTS idx_conversions_creator_id ON conversions(creator_id);
CREATE INDEX IF NOT EXISTS idx_conversions_status ON conversions(status);
CREATE INDEX IF NOT EXISTS idx_conversions_domain_context ON conversions(domain_context_id);
CREATE INDEX IF NOT EXISTS idx_conversion_trials_conversion_id ON conversion_provider_trials(conversion_id);
CREATE INDEX IF NOT EXISTS idx_conversion_trials_provider_code ON conversion_provider_trials(provider_code);
