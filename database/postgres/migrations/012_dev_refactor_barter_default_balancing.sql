-- 012_dev_refactor_barter_default_balancing.sql

ALTER TABLE barter_wallet_balancing_configs
    ADD COLUMN IF NOT EXISTS default_balancing BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS default_wallet_id VARCHAR(255) NOT NULL DEFAULT '';
