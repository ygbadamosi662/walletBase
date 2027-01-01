-- 001_create_creators_and_auth_tables.sql

CREATE TABLE IF NOT EXISTS creators (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS creator_credentials (
    id VARCHAR(255) PRIMARY KEY,
    creator_id VARCHAR(255) NOT NULL REFERENCES creators(id),
    name VARCHAR(255) NOT NULL DEFAULT '',
    key_prefix VARCHAR(64) NOT NULL UNIQUE,
    key_hash VARCHAR(64) NOT NULL,
    revoked_at TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
