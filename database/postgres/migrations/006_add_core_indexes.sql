-- 006_add_core_indexes.sql

CREATE INDEX IF NOT EXISTS idx_creator_credentials_creator_id ON creator_credentials(creator_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_creator_id ON audit_events(creator_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_domain_id ON audit_events(domain_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_resource ON audit_events(resource_type, resource_id);

CREATE INDEX IF NOT EXISTS idx_value_units_status ON value_units(status);
CREATE INDEX IF NOT EXISTS idx_value_units_category ON value_units(category);

CREATE INDEX IF NOT EXISTS idx_custom_values_creator_id ON custom_values(creator_id);
CREATE INDEX IF NOT EXISTS idx_custom_values_status ON custom_values(status);
CREATE INDEX IF NOT EXISTS idx_custom_values_backing_unit ON custom_values(backing_value_unit_id);

CREATE INDEX IF NOT EXISTS idx_domains_creator_id ON domains(creator_id);
CREATE INDEX IF NOT EXISTS idx_domains_status ON domains(status);

CREATE INDEX IF NOT EXISTS idx_wallets_domain_id ON wallets(domain_id);
CREATE INDEX IF NOT EXISTS idx_wallets_owner ON wallets(owner_type, owner_id);
CREATE INDEX IF NOT EXISTS idx_wallets_status ON wallets(status);
