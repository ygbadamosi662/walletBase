-- 010_create_localization_tables.sql

CREATE TABLE IF NOT EXISTS localization_onboards (
    id VARCHAR(255) PRIMARY KEY,
    domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS localization_onboard_members (
    id VARCHAR(255) PRIMARY KEY,
    onboard_id VARCHAR(255) NOT NULL REFERENCES localization_onboards(id),
    wallet_id VARCHAR(255) NOT NULL REFERENCES wallets(id),
    holder_id VARCHAR(255) NOT NULL,
    added_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (onboard_id, wallet_id)
);

CREATE TABLE IF NOT EXISTS localization_integrations (
    id VARCHAR(255) PRIMARY KEY,
    domain_a_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    domain_b_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    onboard_id VARCHAR(255) NOT NULL REFERENCES localization_onboards(id),
    allow_a_to_b BOOLEAN NOT NULL DEFAULT FALSE,
    allow_b_to_a BOOLEAN NOT NULL DEFAULT FALSE,
    a_to_b_allow_prepaid BOOLEAN NOT NULL DEFAULT TRUE,
    a_to_b_allow_postpaid BOOLEAN NOT NULL DEFAULT FALSE,
    a_to_b_min_postpaid NUMERIC NOT NULL DEFAULT 0 CHECK (a_to_b_min_postpaid >= 0),
    a_to_b_max_postpaid NUMERIC NOT NULL DEFAULT 0 CHECK (a_to_b_max_postpaid >= 0),
    b_to_a_allow_prepaid BOOLEAN NOT NULL DEFAULT TRUE,
    b_to_a_allow_postpaid BOOLEAN NOT NULL DEFAULT FALSE,
    b_to_a_min_postpaid NUMERIC NOT NULL DEFAULT 0 CHECK (b_to_a_min_postpaid >= 0),
    b_to_a_max_postpaid NUMERIC NOT NULL DEFAULT 0 CHECK (b_to_a_max_postpaid >= 0),
    status VARCHAR(50) NOT NULL CHECK (status IN ('draft', 'pending_acceptance', 'effective', 'suspended', 'terminated_settling', 'completed')),
    accepted_by_a BOOLEAN NOT NULL DEFAULT FALSE,
    accepted_by_b BOOLEAN NOT NULL DEFAULT FALSE,
    accepted_a_at TIMESTAMPTZ,
    accepted_b_at TIMESTAMPTZ,
    termination_proposed_by_a BOOLEAN NOT NULL DEFAULT FALSE,
    termination_proposed_by_b BOOLEAN NOT NULL DEFAULT FALSE,
    last_reactivated_at TIMESTAMPTZ,
    terminated_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (domain_a_id <> domain_b_id)
);

CREATE TABLE IF NOT EXISTS localization_amendments (
    id VARCHAR(255) PRIMARY KEY,
    integration_id VARCHAR(255) NOT NULL REFERENCES localization_integrations(id),
    proposed_by_domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    a_to_b_allow_prepaid BOOLEAN NOT NULL,
    a_to_b_allow_postpaid BOOLEAN NOT NULL,
    a_to_b_min_postpaid NUMERIC NOT NULL CHECK (a_to_b_min_postpaid >= 0),
    a_to_b_max_postpaid NUMERIC NOT NULL CHECK (a_to_b_max_postpaid >= 0),
    b_to_a_allow_prepaid BOOLEAN NOT NULL,
    b_to_a_allow_postpaid BOOLEAN NOT NULL,
    b_to_a_min_postpaid NUMERIC NOT NULL CHECK (b_to_a_min_postpaid >= 0),
    b_to_a_max_postpaid NUMERIC NOT NULL CHECK (b_to_a_max_postpaid >= 0),
    accepted_by_a BOOLEAN NOT NULL DEFAULT FALSE,
    accepted_by_b BOOLEAN NOT NULL DEFAULT FALSE,
    status VARCHAR(50) NOT NULL CHECK (status IN ('pending', 'accepted', 'rejected')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS localization_purchasing_configs (
    id VARCHAR(255) PRIMARY KEY,
    integration_id VARCHAR(255) NOT NULL REFERENCES localization_integrations(id),
    purchasing_domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    selling_domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    auto_postpaid_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    replenish_amount NUMERIC NOT NULL DEFAULT 0 CHECK (replenish_amount >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (integration_id, purchasing_domain_id, selling_domain_id)
);

CREATE TABLE IF NOT EXISTS localization_purchases (
    id VARCHAR(255) PRIMARY KEY,
    integration_id VARCHAR(255) NOT NULL REFERENCES localization_integrations(id),
    purchasing_domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    selling_domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    integrated_wallet_id VARCHAR(255) NOT NULL REFERENCES wallets(id),
    position_id VARCHAR(255) NOT NULL UNIQUE REFERENCES positions(id),
    arrangement VARCHAR(50) NOT NULL CHECK (arrangement IN ('prepaid', 'postpaid')),
    quantity NUMERIC NOT NULL CHECK (quantity > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_loc_onboards_domain_id ON localization_onboards(domain_id);
CREATE INDEX IF NOT EXISTS idx_loc_onboard_members_onboard ON localization_onboard_members(onboard_id);
CREATE INDEX IF NOT EXISTS idx_loc_onboard_members_holder ON localization_onboard_members(holder_id);
CREATE INDEX IF NOT EXISTS idx_loc_integrations_domain_a ON localization_integrations(domain_a_id);
CREATE INDEX IF NOT EXISTS idx_loc_integrations_domain_b ON localization_integrations(domain_b_id);
CREATE INDEX IF NOT EXISTS idx_loc_integrations_status ON localization_integrations(status);
CREATE INDEX IF NOT EXISTS idx_loc_amendments_integration ON localization_amendments(integration_id);
CREATE INDEX IF NOT EXISTS idx_loc_purchases_integration ON localization_purchases(integration_id);
CREATE INDEX IF NOT EXISTS idx_loc_purchases_purchasing ON localization_purchases(integration_id, purchasing_domain_id, selling_domain_id);
