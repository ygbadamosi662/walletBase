-- 011_create_barter_exchange_tables.sql

CREATE TABLE IF NOT EXISTS barter_platform_defaults (
    id VARCHAR(64) PRIMARY KEY,
    preparation_timeout_seconds BIGINT NOT NULL DEFAULT 60 CHECK (preparation_timeout_seconds > 0),
    default_ttl_seconds BIGINT NOT NULL DEFAULT 300 CHECK (default_ttl_seconds > 0),
    min_ttl_seconds BIGINT NOT NULL DEFAULT 30 CHECK (min_ttl_seconds > 0),
    max_ttl_seconds BIGINT NOT NULL DEFAULT 86400 CHECK (max_ttl_seconds >= min_ttl_seconds),
    default_retry_intervals_seconds JSONB NOT NULL DEFAULT '[5, 15, 30]'::jsonb,
    default_max_retries INT NOT NULL DEFAULT 3 CHECK (default_max_retries >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO barter_platform_defaults (
    id, preparation_timeout_seconds, default_ttl_seconds, min_ttl_seconds, max_ttl_seconds,
    default_retry_intervals_seconds, default_max_retries
) VALUES ('default', 60, 300, 30, 86400, '[5, 15, 30]'::jsonb, 3)
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS barter_wallet_balancing_configs (
    id VARCHAR(255) PRIMARY KEY,
    integration_id VARCHAR(255) NOT NULL REFERENCES localization_integrations(id),
    domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    default_balancing BOOLEAN NOT NULL DEFAULT FALSE,
    rules JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (integration_id, domain_id)
);

CREATE TABLE IF NOT EXISTS barter_position_purchasing_configs (
    id VARCHAR(255) PRIMARY KEY,
    integration_id VARCHAR(255) NOT NULL REFERENCES localization_integrations(id),
    purchasing_domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    selling_domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    rules JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (integration_id, purchasing_domain_id, selling_domain_id)
);

CREATE TABLE IF NOT EXISTS barter_auto_call_in_configs (
    id VARCHAR(255) PRIMARY KEY,
    integration_id VARCHAR(255) NOT NULL REFERENCES localization_integrations(id),
    domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    retry_intervals_seconds JSONB NOT NULL DEFAULT '[5, 15, 30]'::jsonb,
    max_retries INT NOT NULL DEFAULT 3 CHECK (max_retries >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (integration_id, domain_id)
);

CREATE TABLE IF NOT EXISTS barter_exchanges (
    id VARCHAR(255) PRIMARY KEY,
    requesting_domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    purchasing_domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    integration_id VARCHAR(255) NOT NULL REFERENCES localization_integrations(id),
    participating_holder_id VARCHAR(255) NOT NULL,
    participating_wallet_id VARCHAR(255) NOT NULL REFERENCES wallets(id),
    integrated_wallet_id VARCHAR(255) NOT NULL REFERENCES wallets(id),
    requested_custom_value_id VARCHAR(255) NOT NULL REFERENCES custom_values(id),
    requested_amount NUMERIC NOT NULL CHECK (requested_amount > 0),
    converted_custom_value_id VARCHAR(255) NOT NULL REFERENCES custom_values(id),
    converted_amount NUMERIC NOT NULL CHECK (converted_amount > 0),
    conversion_id VARCHAR(255) NOT NULL REFERENCES conversions(id),
    status VARCHAR(50) NOT NULL CHECK (status IN ('preparing', 'ready_for_call_in', 'executed', 'cancelled', 'expired', 'preparation_failed')),
    preparation_timeout_seconds BIGINT NOT NULL CHECK (preparation_timeout_seconds > 0),
    preparation_started_at TIMESTAMPTZ NOT NULL,
    preparation_completed_at TIMESTAMPTZ,
    preparation_failure_reason TEXT NOT NULL DEFAULT '',
    effective_ttl_seconds BIGINT NOT NULL CHECK (effective_ttl_seconds > 0),
    ready_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    auto_call_in_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    retry_intervals_seconds JSONB NOT NULL DEFAULT '[]'::jsonb,
    max_retries INT NOT NULL DEFAULT 0,
    retry_attempt_count INT NOT NULL DEFAULT 0,
    next_retry_at TIMESTAMPTZ,
    executed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    expired_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS wallet_balance_locks (
    id VARCHAR(255) PRIMARY KEY,
    barter_exchange_id VARCHAR(255) NOT NULL UNIQUE REFERENCES barter_exchanges(id),
    wallet_id VARCHAR(255) NOT NULL REFERENCES wallets(id),
    amount NUMERIC NOT NULL CHECK (amount > 0),
    status VARCHAR(50) NOT NULL CHECK (status IN ('active', 'released', 'consumed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    released_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS barter_reservations (
    id VARCHAR(255) PRIMARY KEY,
    barter_exchange_id VARCHAR(255) NOT NULL REFERENCES barter_exchanges(id),
    owner_domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    kind VARCHAR(50) NOT NULL CHECK (kind IN ('essential', 'optional')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (barter_exchange_id, kind)
);

CREATE TABLE IF NOT EXISTS barter_obligations (
    id VARCHAR(255) PRIMARY KEY,
    barter_exchange_id VARCHAR(255) NOT NULL REFERENCES barter_exchanges(id),
    reservation_id VARCHAR(255) REFERENCES barter_reservations(id),
    obligation_type VARCHAR(50) NOT NULL CHECK (obligation_type IN ('barter', 'wallet_balancing', 'position_purchasing')),
    owner_domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    origin_config_id VARCHAR(255) NOT NULL DEFAULT '',
    definition JSONB NOT NULL,
    outcome_status VARCHAR(50) NOT NULL DEFAULT 'pending' CHECK (outcome_status IN ('pending', 'succeeded', 'failed')),
    failure_reason TEXT NOT NULL DEFAULT '',
    resulting_position_id VARCHAR(255) REFERENCES positions(id),
    executed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS barter_call_in_attempts (
    id VARCHAR(255) PRIMARY KEY,
    barter_exchange_id VARCHAR(255) NOT NULL REFERENCES barter_exchanges(id),
    source VARCHAR(50) NOT NULL CHECK (source IN ('manual', 'automatic')),
    initiated_by_domain_id VARCHAR(255) NOT NULL,
    outcome VARCHAR(50) NOT NULL CHECK (outcome IN ('succeeded', 'failed')),
    failure_reason TEXT NOT NULL DEFAULT '',
    attempt_timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_barter_exchanges_req_dom ON barter_exchanges(requesting_domain_id);
CREATE INDEX IF NOT EXISTS idx_barter_exchanges_pur_dom ON barter_exchanges(purchasing_domain_id);
CREATE INDEX IF NOT EXISTS idx_barter_exchanges_integration ON barter_exchanges(integration_id);
CREATE INDEX IF NOT EXISTS idx_barter_exchanges_holder ON barter_exchanges(participating_holder_id);
CREATE INDEX IF NOT EXISTS idx_barter_exchanges_status ON barter_exchanges(status);
CREATE INDEX IF NOT EXISTS idx_wallet_balance_locks_wallet_active ON wallet_balance_locks(wallet_id, status);
CREATE INDEX IF NOT EXISTS idx_barter_obligations_exchange ON barter_obligations(barter_exchange_id);
CREATE INDEX IF NOT EXISTS idx_barter_call_in_attempts_exchange ON barter_call_in_attempts(barter_exchange_id);
