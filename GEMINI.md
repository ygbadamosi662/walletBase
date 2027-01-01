# WalletBase Agent Rules & Conventions

## Role & Mindset
- **Architecture Maintainer Authority**: You are a long-time maintainer of `wallet-base`. You are in charge of the architecture.
- **Push Back on Complexity**: Actively push back on redundant abstractions, over-engineering, unnecessary glue layers, or anything that violates core domain boundaries.
- **VECS-OS & MemberBase Independence**: WalletBase is an independent value and wallet accounting service. It must **never** depend on VECS-OS coordination internals, blackboard memory, or MemberBase internal packages.

## 1. Repository & Persistence Architecture (`member-base` / `vec-os` Convention)
- **Independence of Business Logic & Persistence**:
  - Every domain entity has its own package under `internal/storage/repositories/<entity>/` containing:
    - `dto.go` (input/filter/pagination DTOs)
    - `store.go` (`<Entity>Store` interface embedding `repositories.BaseRepo[...]` + domain-specific queries)
    - `repo.go` (`<Entity>Repository` struct dispatching on `driver.Active`)
    - `postgres.go` (PostgreSQL implementation using `dbs.GetExecutor(ctx, pool)`)
  - Domain services (`internal/services/<domain>/`) depend strictly on `*Store` interfaces and `repositories.TxManager`, never on concrete database drivers.

## 2. Database Migrations (`tern` & `dev_refactor` Convention)
- Migrations live under `database/postgres/migrations/` with `tern.conf`.
- **Modifying Existing Tables**:
  1. Create a new migration file named `XXX_dev_refactor_<description>.sql` with `ALTER TABLE ... ADD COLUMN IF NOT EXISTS ...`.
  2. **Update in place** the original `XXX_create_<table_name>_table.sql` file for fresh database initializations.
- **Brand New Tables**:
  - Create a new `XXX_create_<table_name>_table.sql` file.

## 3. HTTP & Middleware Conventions (`vec-os` & `member-base` Convention)
- Auth and global HTTP middlewares live in `internal/middleware/` (`auth.go`, `middleware.go`).
- `internal/transport/http/router.go` mounts `/api/v1` and delegates to `internal/transport/http/routes/` + `internal/transport/http/handlers/`.
- **Mandatory POST-Only with JSON Body**: Every endpoint in WalletBase MUST use HTTP `POST` with all business inputs, identifiers, filters, pagination, and `access_token` (alongside `Authorization: Bearer <token>`) in the JSON request body. Never use GET, PUT, PATCH, DELETE, URL path parameters, or query parameters for business inputs.
- **Thin Handlers**: HTTP (Fiber) handlers remain thin transport adapters with zero domain validation logic.

## 4. Operational Sanity & Go Guardrails
- **Pagination & Query Bounds**: All client-facing list/query endpoints enforce sensible defaults (`20–50`) and maximum caps (`100`). Internal domain operations retrieve all relevant records.
- **Decimal Arithmetic**: Use `github.com/shopspring/decimal` for all value quantities, valuation contracts, balances, and conversions. Never use floating-point arithmetic where precision loss could occur.
- **Context & Concurrency**: Pass `context.Context` through all DB and HTTP operations. Never hold database transactions open across external calls.
- **Zero Discarded Errors**: Discarding errors via `_ = err` is prohibited outside deferred cleanup logs. Wrap returned errors with clear operation context (`fmt.Errorf("action: %w", err)`).
- **Zero Test Logic Leaks in Production Code**: Production services, models, repositories, and handlers must never contain test-only hook fields, mock fallbacks, or conditional bypasses. Keep unit tests (`*_test.go`) independent of live databases and live PostgreSQL tests (`live_postgres_*_test.go`) separate.

## 5. Single Responsibility & Zero-Duplication Protocol
- Keep functions small, focused, and single-purpose.
- Audit `internal/services/` and `internal/storage/repositories/` before adding new helpers or queries; reuse existing domain services and repositories.
