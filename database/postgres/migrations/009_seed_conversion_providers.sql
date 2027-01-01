-- 009_seed_conversion_providers.sql

INSERT INTO conversion_providers (id, code, name, supported, max_rate_age_seconds)
VALUES
    ('cp-open-er-api', 'open_er_api', 'Open Exchange Rates API (Free Fiat)', TRUE, 86400),
    ('cp-frankfurter', 'frankfurter', 'Frankfurter ECB API (Free Fiat)', TRUE, 86400),
    ('cp-coingecko', 'coingecko', 'CoinGecko Public API (Free Crypto)', TRUE, 300)
ON CONFLICT (code) DO NOTHING;

INSERT INTO platform_conversion_preferences (position, provider_code)
VALUES
    (1, 'open_er_api'),
    (2, 'frankfurter'),
    (3, 'coingecko')
ON CONFLICT DO NOTHING;
