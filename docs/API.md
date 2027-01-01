# WalletBase HTTP API (Prompt 1 Foundation)

All WalletBase endpoints use **HTTP POST** with JSON request bodies. No `GET`, `PUT`, `PATCH`, `DELETE`, URL path parameters, or query parameters are used for business inputs.

## Authentication

Protected endpoints accept either:
- `Authorization: Bearer <token>` header, OR
- `"access_token": "<token>"` in the JSON request body (VECS OS convention).

Platform administration endpoints (`/api/v1/admin/*`) require `PLATFORM_ADMIN_KEY`.

---

## Health

- `POST /health` -> `200 OK` `{ "status": "ok", "service": "wallet-base" }`

## Creators

- `POST /api/v1/creators/create` (public)
  - Body: `{ "name": "Acme", "initial_key_name": "default" }`
  - Response (`201`): `{ "creator": {...}, "credential": {...}, "api_key": "wb_..." }`
- `POST /api/v1/creators/get`
- `POST /api/v1/creators/credentials/list`
- `POST /api/v1/creators/credentials/issue` (`{ "name": "ci" }`)
- `POST /api/v1/creators/credentials/rotate` (`{ "credential_id": "..." }`)
- `POST /api/v1/creators/credentials/revoke` (`{ "credential_id": "..." }`)

## Recognised Materialistic Value Units

- `POST /api/v1/admin/value-units/create` (admin)
  - Body: `{ "code": "CAD", "name": "Canadian Dollar", "category": "fiat", "symbol": "$", "decimals": 2 }`
- `POST /api/v1/admin/value-units/activate` (`{ "value_unit_id": "..." }`)
- `POST /api/v1/admin/value-units/deactivate` (`{ "value_unit_id": "..." }`)
- `POST /api/v1/admin/value-units/retire` (`{ "value_unit_id": "..." }`)
- `POST /api/v1/value-units/get` (`{ "value_unit_id": "..." }` or `{ "code": "USD" }`)
- `POST /api/v1/value-units/list` (`{ "category": "fiat", "status": "active", "page": 1, "size": 20 }`)

## Custom Values

- `POST /api/v1/custom-values/create`
  - Body: `{ "code": "CustomCredit", "name": "Custom Credit", "description": "...", "backing_value_unit_id": "vu-usd", "backing_amount": "2.00" }`
- `POST /api/v1/custom-values/get` (`{ "custom_value_id": "..." }`)
- `POST /api/v1/custom-values/list` (`{ "status": "active", "page": 1, "size": 20 }`)
- `POST /api/v1/custom-values/update` (`{ "custom_value_id": "...", "name": "...", "description": "..." }`)
- `POST /api/v1/custom-values/deactivate` (`{ "custom_value_id": "..." }`)
- `POST /api/v1/custom-values/reactivate` (`{ "custom_value_id": "..." }`)
- `POST /api/v1/custom-values/invalidate` (`{ "custom_value_id": "...", "reason": "..." }`)
- `POST /api/v1/custom-values/restore-validity` (`{ "custom_value_id": "..." }`)
- `POST /api/v1/custom-values/retire` (`{ "custom_value_id": "..." }`)

## Domains

- `POST /api/v1/domains/create`
  - Body: `{ "custom_value_id": "...", "name": "Acme Domain", "description": "..." }`
- `POST /api/v1/domains/get` (`{ "domain_id": "..." }`)
- `POST /api/v1/domains/list` (`{ "status": "active", "page": 1, "size": 20 }`)
- `POST /api/v1/domains/update` (`{ "domain_id": "...", "name": "...", "description": "..." }`)
- `POST /api/v1/domains/deactivate` (`{ "domain_id": "..." }`)
- `POST /api/v1/domains/reactivate` (`{ "domain_id": "..." }`)
- `POST /api/v1/domains/retire` (`{ "domain_id": "..." }`)

## Wallets

- `POST /api/v1/wallets/create`
  - Body: `{ "domain_id": "...", "owner_type": "individual", "owner_id": "holder-123" }` (or `"owner_type": "domain"`)
- `POST /api/v1/wallets/get` (`{ "wallet_id": "..." }`)
- `POST /api/v1/wallets/list` (`{ "domain_id": "...", "owner_type": "individual", "status": "active", "page": 1, "size": 20 }`)
- `POST /api/v1/wallets/activate` (`{ "wallet_id": "..." }`)
- `POST /api/v1/wallets/deactivate` (`{ "wallet_id": "..." }`)
- `POST /api/v1/wallets/close` (`{ "wallet_id": "..." }`)
- `POST /api/v1/wallets/balance/get` (`{ "wallet_id": "..." }`)
- `POST /api/v1/wallets/accounting/list` (`{ "wallet_id": "...", "domain_id": "...", "record_type": "position|usage", "page": 1, "size": 20 }`)

## Positions

- `POST /api/v1/positions/create`
  - Body: `{ "domain_id": "...", "wallet_id": "...", "quantity": "100", "reference": { "type": "localized-integration", "reference_id": "loc-1", "url": "https://..." } }` (`reference` optional)
- `POST /api/v1/positions/get` (`{ "position_id": "..." }`)
- `POST /api/v1/positions/list` (`{ "domain_id": "...", "wallet_id": "...", "settled": false, "reference_type": "...", "reference_id": "...", "page": 1, "size": 20 }`)
- `POST /api/v1/positions/unsettled/list` (`{ "domain_id": "...", "wallet_id": "...", "page": 1, "size": 20 }`)
- `POST /api/v1/positions/settle` (`{ "position_id": "..." }`)
- `POST /api/v1/positions/bulk-settle` (`{ "position_ids": [...], "wallet_id": "...", "wallet_ids": [...], "domain_id": "...", "reference_type": "...", "reference_id": "..." }`)

## Usages

- `POST /api/v1/usages/create`
  - Body: `{ "domain_id": "...", "wallet_id": "...", "quantity": "30", "reference": { "type": "coordination-cost", "reference_id": "coord-1" } }` (`reference` mandatory)
- `POST /api/v1/usages/get` (`{ "usage_id": "..." }`)
- `POST /api/v1/usages/list` (`{ "domain_id": "...", "wallet_id": "...", "reference_type": "...", "reference_id": "...", "page": 1, "size": 20 }`)

## Conversion

- `POST /api/v1/conversions/create`
  - Body: `{ "source_type": "custom_value|value_unit", "source_id": "...", "source_amount": "10", "destination_type": "custom_value|value_unit", "destination_id": "...", "domain_context_id": "...", "provider_preferences": ["..."] }`
- `POST /api/v1/conversions/get` (`{ "conversion_id": "..." }`)
- `POST /api/v1/conversions/list` (`{ "domain_context_id": "...", "status": "succeeded|failed", "page": 1, "size": 20 }`)
- `POST /api/v1/conversions/trials/list` (`{ "conversion_id": "..." }`)
- `POST /api/v1/conversion/providers/list` (`{ "supported_only": true }`)
- `POST /api/v1/conversion/providers/trials/list` (`{ "provider_code": "...", "page": 1, "size": 20 }`)
- `POST /api/v1/conversion/providers/performance/get` (`{ "provider_code": "..." }`)
- `POST /api/v1/conversion/platform-preferences/get`
- `POST /api/v1/domains/conversion-preferences/get` (`{ "domain_id": "..." }`)
- `POST /api/v1/domains/conversion-preferences/update` (`{ "domain_id": "...", "providers": ["..."] }`)
- `POST /api/v1/admin/conversion/providers/upsert` (admin)
- `POST /api/v1/admin/conversion/providers/support` (admin)
- `POST /api/v1/admin/conversion/platform-preferences/update` (admin)

## Localization

- **Onboards**: `POST /api/v1/localization/onboards/{create,get,list}`, `POST /api/v1/localization/onboards/members/{add,bulk-add,remove,bulk-remove,list}`
- **Integrations**: `POST /api/v1/localization/integrations/{create,get,list,accept,suspend,reactivate,complete}`
- **Amendments & Controls**: `POST /api/v1/localization/integrations/amendments/{propose,accept,reject}`, `POST /api/v1/localization/integrations/directions/update`, `POST /api/v1/localization/integrations/onboard/update`, `POST /api/v1/localization/integrations/termination/{propose,accept}`
- **Integrated Wallets & Purchasing**: `POST /api/v1/localization/integrated-wallets/get-or-create`, `POST /api/v1/localization/purchasing-config/{get,update}`, `POST /api/v1/localization/postpaid-obligations/get`, `POST /api/v1/localization/positions/purchase`

## BarterExchange

- **Lifecycle**: `POST /api/v1/barter-exchanges/{initiate,get,list,call-in,cancel}`
- **Inspection**: `POST /api/v1/barter-exchanges/call-in/{eligibility,attempts/list}`, `POST /api/v1/barter-exchanges/preparation/status`, `POST /api/v1/barter-exchanges/{reservations/list,obligations/list}`
- **Configurations**: `POST /api/v1/barter-exchanges/configs/wallet-balancing/{get,update}`, `POST /api/v1/barter-exchanges/configs/position-purchasing/{get,update}`, `POST /api/v1/barter-exchanges/configs/auto-call-in/{get,update}`, `POST /api/v1/barter-exchanges/defaults/get`, `POST /api/v1/admin/barter-exchanges/defaults/update` (admin)
