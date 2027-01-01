-- 007_create_positions_and_usages_tables.sql

CREATE TABLE IF NOT EXISTS positions (
    id VARCHAR(255) PRIMARY KEY,
    domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    wallet_id VARCHAR(255) NOT NULL REFERENCES wallets(id),
    custom_value_id VARCHAR(255) NOT NULL REFERENCES custom_values(id),
    quantity NUMERIC NOT NULL CHECK (quantity > 0),
    settled BOOLEAN NOT NULL DEFAULT FALSE,
    settled_at TIMESTAMPTZ,
    reference_type VARCHAR(100),
    reference_id VARCHAR(255),
    reference_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (
        (reference_type IS NULL AND reference_id IS NULL AND reference_url IS NULL)
        OR (reference_type IS NOT NULL AND reference_id IS NOT NULL)
    )
);

CREATE OR REPLACE FUNCTION guard_position_immutability()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'positions are immutable and cannot be deleted';
    END IF;
    IF OLD.id IS DISTINCT FROM NEW.id
       OR OLD.domain_id IS DISTINCT FROM NEW.domain_id
       OR OLD.wallet_id IS DISTINCT FROM NEW.wallet_id
       OR OLD.custom_value_id IS DISTINCT FROM NEW.custom_value_id
       OR OLD.quantity IS DISTINCT FROM NEW.quantity
       OR OLD.reference_type IS DISTINCT FROM NEW.reference_type
       OR OLD.reference_id IS DISTINCT FROM NEW.reference_id
       OR OLD.reference_url IS DISTINCT FROM NEW.reference_url
       OR OLD.created_at IS DISTINCT FROM NEW.created_at THEN
        RAISE EXCEPTION 'position accounting attributes are immutable';
    END IF;
    IF OLD.settled = TRUE AND NEW.settled = FALSE THEN
        RAISE EXCEPTION 'settled position cannot transition back to unsettled';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_positions_immutable ON positions;
CREATE TRIGGER trg_positions_immutable
BEFORE UPDATE OR DELETE ON positions
FOR EACH ROW EXECUTE FUNCTION guard_position_immutability();

CREATE TABLE IF NOT EXISTS usages (
    id VARCHAR(255) PRIMARY KEY,
    domain_id VARCHAR(255) NOT NULL REFERENCES domains(id),
    wallet_id VARCHAR(255) NOT NULL REFERENCES wallets(id),
    custom_value_id VARCHAR(255) NOT NULL REFERENCES custom_values(id),
    quantity NUMERIC NOT NULL CHECK (quantity > 0),
    reference_type VARCHAR(100) NOT NULL,
    reference_id VARCHAR(255) NOT NULL,
    reference_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE OR REPLACE FUNCTION reject_usage_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'usages are immutable and cannot be modified or deleted';
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_usages_immutable ON usages;
CREATE TRIGGER trg_usages_immutable
BEFORE UPDATE OR DELETE ON usages
FOR EACH ROW EXECUTE FUNCTION reject_usage_mutation();

CREATE INDEX IF NOT EXISTS idx_positions_domain_id ON positions(domain_id);
CREATE INDEX IF NOT EXISTS idx_positions_wallet_id ON positions(wallet_id);
CREATE INDEX IF NOT EXISTS idx_positions_settled ON positions(domain_id, settled);
CREATE INDEX IF NOT EXISTS idx_positions_wallet_settled ON positions(wallet_id, settled);
CREATE INDEX IF NOT EXISTS idx_positions_reference ON positions(reference_type, reference_id);

CREATE INDEX IF NOT EXISTS idx_usages_domain_id ON usages(domain_id);
CREATE INDEX IF NOT EXISTS idx_usages_wallet_id ON usages(wallet_id);
CREATE INDEX IF NOT EXISTS idx_usages_reference ON usages(reference_type, reference_id);
