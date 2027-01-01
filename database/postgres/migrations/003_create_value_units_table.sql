-- 003_create_value_units_table.sql

CREATE TABLE IF NOT EXISTS value_units (
    id VARCHAR(255) PRIMARY KEY,
    code VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    category VARCHAR(50) NOT NULL CHECK (category IN ('fiat', 'crypto', 'commodity', 'other')),
    symbol VARCHAR(32) NOT NULL DEFAULT '',
    decimals INT NOT NULL DEFAULT 2 CHECK (decimals >= 0 AND decimals <= 36),
    status VARCHAR(50) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'retired')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    retired_at TIMESTAMPTZ
);

INSERT INTO value_units (id, code, name, category, symbol, decimals, status)
VALUES
    ('vu-usd', 'USD', 'United States Dollar', 'fiat', '$', 2, 'active'),
    ('vu-ngn', 'NGN', 'Nigerian Naira', 'fiat', '₦', 2, 'active'),
    ('vu-eur', 'EUR', 'Euro', 'fiat', '€', 2, 'active'),
    ('vu-gbp', 'GBP', 'British Pound Sterling', 'fiat', '£', 2, 'active'),
    ('vu-btc', 'BTC', 'Bitcoin', 'crypto', '₿', 8, 'active'),
    ('vu-eth', 'ETH', 'Ethereum', 'crypto', 'Ξ', 18, 'active'),
    ('vu-usdt', 'USDT', 'Tether USD', 'crypto', '₮', 6, 'active'),
    ('vu-usdc', 'USDC', 'USD Coin', 'crypto', '$', 6, 'active')
ON CONFLICT (code) DO NOTHING;
