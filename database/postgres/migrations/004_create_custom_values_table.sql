-- 004_create_custom_values_table.sql

CREATE TABLE IF NOT EXISTS custom_values (
    id VARCHAR(255) PRIMARY KEY,
    creator_id VARCHAR(255) NOT NULL REFERENCES creators(id),
    code VARCHAR(64) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    backing_value_unit_id VARCHAR(255) NOT NULL REFERENCES value_units(id),
    backing_amount NUMERIC NOT NULL CHECK (backing_amount > 0),
    status VARCHAR(50) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'invalid', 'retired')),
    invalidation_reason TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    retired_at TIMESTAMPTZ,
    UNIQUE (creator_id, code)
);

CREATE OR REPLACE FUNCTION reject_custom_value_contract_mutation()
RETURNS TRIGGER AS $$
BEGIN
    IF OLD.creator_id IS DISTINCT FROM NEW.creator_id
       OR OLD.backing_value_unit_id IS DISTINCT FROM NEW.backing_value_unit_id
       OR OLD.backing_amount IS DISTINCT FROM NEW.backing_amount THEN
        RAISE EXCEPTION 'custom value valuation contract (creator_id, backing_value_unit_id, backing_amount) is immutable';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_custom_values_immutable_contract ON custom_values;
CREATE TRIGGER trg_custom_values_immutable_contract
BEFORE UPDATE ON custom_values
FOR EACH ROW EXECUTE FUNCTION reject_custom_value_contract_mutation();
