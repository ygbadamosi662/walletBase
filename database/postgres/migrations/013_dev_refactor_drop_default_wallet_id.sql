-- 013_dev_refactor_drop_default_wallet_id.sql

ALTER TABLE barter_wallet_balancing_configs
    DROP COLUMN IF EXISTS default_wallet_id;
