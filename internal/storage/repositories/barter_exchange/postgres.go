package barter_exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/dbs"
	"wallet-base/internal/storage/repositories"
)

const exchangeSelectCols = `
	id, requesting_domain_id, purchasing_domain_id, integration_id,
	participating_holder_id, participating_wallet_id, integrated_wallet_id,
	requested_custom_value_id, requested_amount, converted_custom_value_id, converted_amount,
	conversion_id, status, preparation_timeout_seconds, preparation_started_at,
	preparation_completed_at, preparation_failure_reason, effective_ttl_seconds,
	ready_at, expires_at, auto_call_in_enabled, retry_intervals_seconds,
	max_retries, retry_attempt_count, next_retry_at, executed_at,
	cancelled_at, expired_at, created_at, updated_at
`

func (r *BarterExchangeRepository) saveExchangePostgres(ctx context.Context, ex *models.BarterExchange) (*models.BarterExchange, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(ex.ID)
	if id == "" {
		id = uuid.NewString()
	}
	retriesJSON, err := json.Marshal(ex.RetryIntervalsSeconds)
	if err != nil {
		return nil, fmt.Errorf("marshal retry intervals: %w", err)
	}
	now := time.Now().UTC()

	row := exec.QueryRow(ctx, fmt.Sprintf(`
		INSERT INTO barter_exchanges (
			id, requesting_domain_id, purchasing_domain_id, integration_id,
			participating_holder_id, participating_wallet_id, integrated_wallet_id,
			requested_custom_value_id, requested_amount, converted_custom_value_id, converted_amount,
			conversion_id, status, preparation_timeout_seconds, preparation_started_at,
			effective_ttl_seconds, auto_call_in_enabled, retry_intervals_seconds,
			max_retries, retry_attempt_count, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7,
			$8, $9, $10, $11,
			$12, $13, $14, $15,
			$16, $17, $18,
			$19, $20, $21, $22
		)
		RETURNING %s
	`, exchangeSelectCols),
		id, ex.RequestingDomainID, ex.PurchasingDomainID, ex.IntegrationID,
		ex.ParticipatingHolderID, ex.ParticipatingWalletID, ex.IntegratedWalletID,
		ex.RequestedCustomValueID, ex.RequestedAmount, ex.ConvertedCustomValueID, ex.ConvertedAmount,
		ex.ConversionID, ex.Status, ex.PreparationTimeoutSeconds, ex.PreparationStartedAt,
		ex.EffectiveTTLSeconds, ex.AutoCallInEnabled, retriesJSON,
		ex.MaxRetries, ex.RetryAttemptCount, now, now)

	saved, err := scanExchange(row)
	if err != nil {
		return nil, repositories.MapPGError("save barter exchange", err)
	}
	return saved, nil
}

func (r *BarterExchangeRepository) findExchangeByIDPostgres(ctx context.Context, id string, forUpdate bool) (*models.BarterExchange, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	query := fmt.Sprintf("SELECT %s FROM barter_exchanges WHERE id = $1", exchangeSelectCols)
	if forUpdate {
		query += " FOR UPDATE"
	}
	saved, err := scanExchange(exec.QueryRow(ctx, query, id))
	if err != nil {
		return nil, repositories.MapPGError("find barter exchange", err)
	}
	return saved, nil
}

func (r *BarterExchangeRepository) findExchangesByFilterPostgres(ctx context.Context, filter ExchangeFilter) (*repositories.PaginationDTO[*models.BarterExchange], error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	page, size, offset := normalizePage(filter.Page, filter.Size)

	clauses := []string{"1=1"}
	args := make([]any, 0, 8)
	if strings.TrimSpace(filter.DomainID) != "" {
		args = append(args, filter.DomainID)
		clauses = append(clauses, fmt.Sprintf("(requesting_domain_id = $%d OR purchasing_domain_id = $%d)", len(args), len(args)))
	}
	if strings.TrimSpace(filter.RequestingDomainID) != "" {
		args = append(args, filter.RequestingDomainID)
		clauses = append(clauses, fmt.Sprintf("requesting_domain_id = $%d", len(args)))
	}
	if strings.TrimSpace(filter.PurchasingDomainID) != "" {
		args = append(args, filter.PurchasingDomainID)
		clauses = append(clauses, fmt.Sprintf("purchasing_domain_id = $%d", len(args)))
	}
	if strings.TrimSpace(filter.IntegrationID) != "" {
		args = append(args, filter.IntegrationID)
		clauses = append(clauses, fmt.Sprintf("integration_id = $%d", len(args)))
	}
	if strings.TrimSpace(filter.ParticipatingHolderID) != "" {
		args = append(args, filter.ParticipatingHolderID)
		clauses = append(clauses, fmt.Sprintf("participating_holder_id = $%d", len(args)))
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		clauses = append(clauses, fmt.Sprintf("status = $%d", len(args)))
	}
	if filter.DueCallInOnly {
		args = append(args, time.Now().UTC())
		clauses = append(clauses, fmt.Sprintf(
			"status = 'ready_for_call_in' AND auto_call_in_enabled = TRUE AND next_retry_at IS NOT NULL AND next_retry_at <= $%d AND (expires_at IS NULL OR expires_at > $%d)",
			len(args), len(args),
		))
	}

	where := strings.Join(clauses, " AND ")
	var total int64
	if err := exec.QueryRow(ctx, "SELECT COUNT(*) FROM barter_exchanges WHERE "+where, args...).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count barter exchanges", err)
	}

	args = append(args, size, offset)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT %s FROM barter_exchanges
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, exchangeSelectCols, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, repositories.MapPGError("list barter exchanges", err)
	}
	defer rows.Close()

	items := make([]*models.BarterExchange, 0)
	for rows.Next() {
		ex, err := scanExchange(rows)
		if err != nil {
			return nil, repositories.MapPGError("scan barter exchange", err)
		}
		items = append(items, ex)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate barter exchanges", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.BarterExchange]{
		Items: items,
		Meta: repositories.PaginationMeta{
			Total: total, TotalPages: totalPages, Page: page, Size: size,
		},
	}, nil
}

func (r *BarterExchangeRepository) listDueAutoCallInsPostgres(ctx context.Context, now time.Time, limit int) ([]*models.BarterExchange, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	if limit <= 0 {
		limit = 50
	} else if limit > 100 {
		limit = 100
	}

	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT %s FROM barter_exchanges
		WHERE status = 'ready_for_call_in'
		  AND auto_call_in_enabled = TRUE
		  AND next_retry_at IS NOT NULL
		  AND next_retry_at <= $1
		ORDER BY next_retry_at ASC
		LIMIT $2
	`, exchangeSelectCols), now.UTC(), limit)
	if err != nil {
		return nil, repositories.MapPGError("list due auto call-ins", err)
	}
	defer rows.Close()

	items := make([]*models.BarterExchange, 0)
	for rows.Next() {
		ex, err := scanExchange(rows)
		if err != nil {
			return nil, repositories.MapPGError("scan due auto call-in", err)
		}
		items = append(items, ex)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate due auto call-ins", err)
	}
	return items, nil
}

func (r *BarterExchangeRepository) updateExchangePostgres(ctx context.Context, ex *models.BarterExchange) (*models.BarterExchange, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	now := time.Now().UTC()
	row := exec.QueryRow(ctx, fmt.Sprintf(`
		UPDATE barter_exchanges
		SET status = $2,
			preparation_completed_at = $3,
			preparation_failure_reason = $4,
			ready_at = $5,
			expires_at = $6,
			retry_attempt_count = $7,
			next_retry_at = $8,
			executed_at = $9,
			cancelled_at = $10,
			expired_at = $11,
			updated_at = $12
		WHERE id = $1
		RETURNING %s
	`, exchangeSelectCols),
		ex.ID, ex.Status, ex.PreparationCompletedAt, ex.PreparationFailureReason,
		ex.ReadyAt, ex.ExpiresAt, ex.RetryAttemptCount, ex.NextRetryAt,
		ex.ExecutedAt, ex.CancelledAt, ex.ExpiredAt, now)

	updated, err := scanExchange(row)
	if err != nil {
		return nil, repositories.MapPGError("update barter exchange", err)
	}
	return updated, nil
}

func (r *BarterExchangeRepository) saveLockPostgres(ctx context.Context, lock *models.WalletBalanceLock) (*models.WalletBalanceLock, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(lock.ID)
	if id == "" {
		id = uuid.NewString()
	}
	now := time.Now().UTC()

	var out models.WalletBalanceLock
	err := exec.QueryRow(ctx, `
		INSERT INTO wallet_balance_locks (id, barter_exchange_id, wallet_id, amount, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, barter_exchange_id, wallet_id, amount, status, created_at, released_at
	`, id, lock.BarterExchangeID, lock.WalletID, lock.Amount, lock.Status, now).Scan(
		&out.ID, &out.BarterExchangeID, &out.WalletID, &out.Amount, &out.Status, &out.CreatedAt, &out.ReleasedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("save wallet balance lock", err)
	}
	return &out, nil
}

func (r *BarterExchangeRepository) findLockByExchangeIDPostgres(ctx context.Context, exchangeID string) (*models.WalletBalanceLock, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var out models.WalletBalanceLock
	err := exec.QueryRow(ctx, `
		SELECT id, barter_exchange_id, wallet_id, amount, status, created_at, released_at
		FROM wallet_balance_locks WHERE barter_exchange_id = $1
	`, exchangeID).Scan(
		&out.ID, &out.BarterExchangeID, &out.WalletID, &out.Amount, &out.Status, &out.CreatedAt, &out.ReleasedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find wallet balance lock", err)
	}
	return &out, nil
}

func (r *BarterExchangeRepository) updateLockStatusPostgres(ctx context.Context, lockID string, status models.BalanceLockStatus) (*models.WalletBalanceLock, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	now := time.Now().UTC()
	var releasedAt *time.Time
	if status == models.BalanceLockReleased || status == models.BalanceLockConsumed {
		releasedAt = &now
	}
	var out models.WalletBalanceLock
	err := exec.QueryRow(ctx, `
		UPDATE wallet_balance_locks
		SET status = $2, released_at = COALESCE(released_at, $3)
		WHERE id = $1
		RETURNING id, barter_exchange_id, wallet_id, amount, status, created_at, released_at
	`, lockID, status, releasedAt).Scan(
		&out.ID, &out.BarterExchangeID, &out.WalletID, &out.Amount, &out.Status, &out.CreatedAt, &out.ReleasedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("update wallet balance lock", err)
	}
	return &out, nil
}

func (r *BarterExchangeRepository) saveReservationPostgres(ctx context.Context, res *models.BarterReservation) (*models.BarterReservation, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(res.ID)
	if id == "" {
		id = uuid.NewString()
	}
	now := time.Now().UTC()

	var out models.BarterReservation
	err := exec.QueryRow(ctx, `
		INSERT INTO barter_reservations (id, barter_exchange_id, owner_domain_id, kind, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, barter_exchange_id, owner_domain_id, kind, created_at
	`, id, res.BarterExchangeID, res.OwnerDomainID, res.Kind, now).Scan(
		&out.ID, &out.BarterExchangeID, &out.OwnerDomainID, &out.Kind, &out.CreatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("save barter reservation", err)
	}
	return &out, nil
}

func (r *BarterExchangeRepository) listReservationsByExchangePostgres(ctx context.Context, exchangeID string) ([]models.BarterReservation, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	rows, err := exec.Query(ctx, `
		SELECT id, barter_exchange_id, owner_domain_id, kind, created_at
		FROM barter_reservations WHERE barter_exchange_id = $1 ORDER BY created_at ASC
	`, exchangeID)
	if err != nil {
		return nil, repositories.MapPGError("list barter reservations", err)
	}
	defer rows.Close()

	out := make([]models.BarterReservation, 0)
	for rows.Next() {
		var r models.BarterReservation
		if err := rows.Scan(&r.ID, &r.BarterExchangeID, &r.OwnerDomainID, &r.Kind, &r.CreatedAt); err != nil {
			return nil, repositories.MapPGError("scan barter reservation", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (r *BarterExchangeRepository) saveObligationPostgres(ctx context.Context, ob *models.BarterObligation) (*models.BarterObligation, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(ob.ID)
	if id == "" {
		id = uuid.NewString()
	}
	now := time.Now().UTC()
	status := ob.OutcomeStatus
	if status == "" {
		status = models.ObligationOutcomePending
	}

	var out models.BarterObligation
	err := exec.QueryRow(ctx, `
		INSERT INTO barter_obligations (
			id, barter_exchange_id, reservation_id, obligation_type, owner_domain_id,
			origin_config_id, definition, outcome_status, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, barter_exchange_id, reservation_id, obligation_type, owner_domain_id,
			origin_config_id, definition, outcome_status, failure_reason, resulting_position_id, executed_at, created_at
	`, id, ob.BarterExchangeID, ob.ReservationID, ob.ObligationType, ob.OwnerDomainID,
		ob.OriginConfigID, ob.Definition, status, now).Scan(
		&out.ID, &out.BarterExchangeID, &out.ReservationID, &out.ObligationType, &out.OwnerDomainID,
		&out.OriginConfigID, &out.Definition, &out.OutcomeStatus, &out.FailureReason, &out.ResultingPositionID,
		&out.ExecutedAt, &out.CreatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("save barter obligation", err)
	}
	return &out, nil
}

func (r *BarterExchangeRepository) listObligationsByExchangePostgres(ctx context.Context, exchangeID string) ([]models.BarterObligation, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	rows, err := exec.Query(ctx, `
		SELECT id, barter_exchange_id, reservation_id, obligation_type, owner_domain_id,
			origin_config_id, definition, outcome_status, failure_reason, resulting_position_id, executed_at, created_at
		FROM barter_obligations WHERE barter_exchange_id = $1 ORDER BY created_at ASC
	`, exchangeID)
	if err != nil {
		return nil, repositories.MapPGError("list barter obligations", err)
	}
	defer rows.Close()

	out := make([]models.BarterObligation, 0)
	for rows.Next() {
		var ob models.BarterObligation
		if err := rows.Scan(
			&ob.ID, &ob.BarterExchangeID, &ob.ReservationID, &ob.ObligationType, &ob.OwnerDomainID,
			&ob.OriginConfigID, &ob.Definition, &ob.OutcomeStatus, &ob.FailureReason, &ob.ResultingPositionID,
			&ob.ExecutedAt, &ob.CreatedAt,
		); err != nil {
			return nil, repositories.MapPGError("scan barter obligation", err)
		}
		out = append(out, ob)
	}
	return out, rows.Err()
}

func (r *BarterExchangeRepository) updateObligationOutcomePostgres(ctx context.Context, id string, status models.ObligationOutcomeStatus, failureReason string, positionID *string) (*models.BarterObligation, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	now := time.Now().UTC()
	var out models.BarterObligation
	err := exec.QueryRow(ctx, `
		UPDATE barter_obligations
		SET outcome_status = $2, failure_reason = $3, resulting_position_id = $4, executed_at = $5
		WHERE id = $1
		RETURNING id, barter_exchange_id, reservation_id, obligation_type, owner_domain_id,
			origin_config_id, definition, outcome_status, failure_reason, resulting_position_id, executed_at, created_at
	`, id, status, failureReason, positionID, now).Scan(
		&out.ID, &out.BarterExchangeID, &out.ReservationID, &out.ObligationType, &out.OwnerDomainID,
		&out.OriginConfigID, &out.Definition, &out.OutcomeStatus, &out.FailureReason, &out.ResultingPositionID,
		&out.ExecutedAt, &out.CreatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("update barter obligation outcome", err)
	}
	return &out, nil
}

func (r *BarterExchangeRepository) saveCallInAttemptPostgres(ctx context.Context, att *models.BarterCallInAttempt) (*models.BarterCallInAttempt, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(att.ID)
	if id == "" {
		id = uuid.NewString()
	}
	now := time.Now().UTC()

	var out models.BarterCallInAttempt
	err := exec.QueryRow(ctx, `
		INSERT INTO barter_call_in_attempts (
			id, barter_exchange_id, source, initiated_by_domain_id, outcome, failure_reason, attempt_timestamp
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, barter_exchange_id, source, initiated_by_domain_id, outcome, failure_reason, attempt_timestamp
	`, id, att.BarterExchangeID, att.Source, att.InitiatedByDomainID, att.Outcome, att.FailureReason, now).Scan(
		&out.ID, &out.BarterExchangeID, &out.Source, &out.InitiatedByDomainID, &out.Outcome, &out.FailureReason, &out.AttemptTimestamp,
	)
	if err != nil {
		return nil, repositories.MapPGError("save barter call-in attempt", err)
	}
	return &out, nil
}

func (r *BarterExchangeRepository) listCallInAttemptsPostgres(ctx context.Context, exchangeID string) ([]models.BarterCallInAttempt, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	rows, err := exec.Query(ctx, `
		SELECT id, barter_exchange_id, source, initiated_by_domain_id, outcome, failure_reason, attempt_timestamp
		FROM barter_call_in_attempts WHERE barter_exchange_id = $1 ORDER BY attempt_timestamp ASC
	`, exchangeID)
	if err != nil {
		return nil, repositories.MapPGError("list barter call-in attempts", err)
	}
	defer rows.Close()

	out := make([]models.BarterCallInAttempt, 0)
	for rows.Next() {
		var a models.BarterCallInAttempt
		if err := rows.Scan(&a.ID, &a.BarterExchangeID, &a.Source, &a.InitiatedByDomainID, &a.Outcome, &a.FailureReason, &a.AttemptTimestamp); err != nil {
			return nil, repositories.MapPGError("scan barter call-in attempt", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *BarterExchangeRepository) getPlatformDefaultsPostgres(ctx context.Context) (*models.BarterPlatformDefaults, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var d models.BarterPlatformDefaults
	var retriesJSON []byte
	err := exec.QueryRow(ctx, `
		SELECT id, preparation_timeout_seconds, default_ttl_seconds, min_ttl_seconds, max_ttl_seconds,
			default_retry_intervals_seconds, default_max_retries, updated_at
		FROM barter_platform_defaults WHERE id = 'default'
	`).Scan(&d.ID, &d.PreparationTimeoutSeconds, &d.DefaultTTLSeconds, &d.MinTTLSeconds, &d.MaxTTLSeconds,
		&retriesJSON, &d.DefaultMaxRetries, &d.UpdatedAt)
	if err != nil {
		return nil, repositories.MapPGError("get barter platform defaults", err)
	}
	if err := json.Unmarshal(retriesJSON, &d.DefaultRetryIntervalsSec); err != nil {
		return nil, fmt.Errorf("unmarshal default retry intervals: %w", err)
	}
	return &d, nil
}

func (r *BarterExchangeRepository) updatePlatformDefaultsPostgres(ctx context.Context, def *models.BarterPlatformDefaults) (*models.BarterPlatformDefaults, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	retriesJSON, err := json.Marshal(def.DefaultRetryIntervalsSec)
	if err != nil {
		return nil, fmt.Errorf("marshal default retry intervals: %w", err)
	}
	now := time.Now().UTC()
	var out models.BarterPlatformDefaults
	var outJSON []byte
	err = exec.QueryRow(ctx, `
		UPDATE barter_platform_defaults
		SET preparation_timeout_seconds = $1, default_ttl_seconds = $2,
			min_ttl_seconds = $3, max_ttl_seconds = $4,
			default_retry_intervals_seconds = $5, default_max_retries = $6, updated_at = $7
		WHERE id = 'default'
		RETURNING id, preparation_timeout_seconds, default_ttl_seconds, min_ttl_seconds, max_ttl_seconds,
			default_retry_intervals_seconds, default_max_retries, updated_at
	`, def.PreparationTimeoutSeconds, def.DefaultTTLSeconds, def.MinTTLSeconds, def.MaxTTLSeconds,
		retriesJSON, def.DefaultMaxRetries, now).Scan(
		&out.ID, &out.PreparationTimeoutSeconds, &out.DefaultTTLSeconds, &out.MinTTLSeconds, &out.MaxTTLSeconds,
		&outJSON, &out.DefaultMaxRetries, &out.UpdatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("update barter platform defaults", err)
	}
	if err := json.Unmarshal(outJSON, &out.DefaultRetryIntervalsSec); err != nil {
		return nil, fmt.Errorf("unmarshal default retry intervals: %w", err)
	}
	return &out, nil
}

func (r *BarterExchangeRepository) upsertWalletBalancingConfigPostgres(ctx context.Context, cfg *models.BarterWalletBalancingConfig) (*models.BarterWalletBalancingConfig, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(cfg.ID)
	if id == "" {
		id = uuid.NewString()
	}
	rulesJSON, err := json.Marshal(cfg.Rules)
	if err != nil {
		return nil, fmt.Errorf("marshal wallet balancing rules: %w", err)
	}
	now := time.Now().UTC()
	var out models.BarterWalletBalancingConfig
	var outJSON []byte
	err = exec.QueryRow(ctx, `
		INSERT INTO barter_wallet_balancing_configs (
			id, integration_id, domain_id, enabled, default_balancing, rules, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (integration_id, domain_id) DO UPDATE SET
			enabled = EXCLUDED.enabled, default_balancing = EXCLUDED.default_balancing,
			rules = EXCLUDED.rules, updated_at = EXCLUDED.updated_at
		RETURNING id, integration_id, domain_id, enabled, default_balancing, rules, created_at, updated_at
	`, id, cfg.IntegrationID, cfg.DomainID, cfg.Enabled, cfg.DefaultBalancing, rulesJSON, now, now).Scan(
		&out.ID, &out.IntegrationID, &out.DomainID, &out.Enabled, &out.DefaultBalancing, &outJSON, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("upsert wallet balancing config", err)
	}
	if err := json.Unmarshal(outJSON, &out.Rules); err != nil {
		return nil, fmt.Errorf("unmarshal wallet balancing rules: %w", err)
	}
	return &out, nil
}

func (r *BarterExchangeRepository) findWalletBalancingConfigPostgres(ctx context.Context, integrationID, domainID string) (*models.BarterWalletBalancingConfig, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var out models.BarterWalletBalancingConfig
	var outJSON []byte
	err := exec.QueryRow(ctx, `
		SELECT id, integration_id, domain_id, enabled, default_balancing, rules, created_at, updated_at
		FROM barter_wallet_balancing_configs WHERE integration_id = $1 AND domain_id = $2
	`, integrationID, domainID).Scan(
		&out.ID, &out.IntegrationID, &out.DomainID, &out.Enabled, &out.DefaultBalancing, &outJSON, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find wallet balancing config", err)
	}
	if err := json.Unmarshal(outJSON, &out.Rules); err != nil {
		return nil, fmt.Errorf("unmarshal wallet balancing rules: %w", err)
	}
	return &out, nil
}

func (r *BarterExchangeRepository) upsertPositionPurchasingConfigPostgres(ctx context.Context, cfg *models.BarterPositionPurchasingConfig) (*models.BarterPositionPurchasingConfig, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(cfg.ID)
	if id == "" {
		id = uuid.NewString()
	}
	rulesJSON, err := json.Marshal(cfg.Rules)
	if err != nil {
		return nil, fmt.Errorf("marshal position purchasing rules: %w", err)
	}
	now := time.Now().UTC()
	var out models.BarterPositionPurchasingConfig
	var outJSON []byte
	err = exec.QueryRow(ctx, `
		INSERT INTO barter_position_purchasing_configs (
			id, integration_id, purchasing_domain_id, selling_domain_id, enabled, rules, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (integration_id, purchasing_domain_id, selling_domain_id) DO UPDATE SET
			enabled = EXCLUDED.enabled, rules = EXCLUDED.rules, updated_at = EXCLUDED.updated_at
		RETURNING id, integration_id, purchasing_domain_id, selling_domain_id, enabled, rules, created_at, updated_at
	`, id, cfg.IntegrationID, cfg.PurchasingDomainID, cfg.SellingDomainID, cfg.Enabled, rulesJSON, now, now).Scan(
		&out.ID, &out.IntegrationID, &out.PurchasingDomainID, &out.SellingDomainID, &out.Enabled, &outJSON, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("upsert position purchasing config", err)
	}
	if err := json.Unmarshal(outJSON, &out.Rules); err != nil {
		return nil, fmt.Errorf("unmarshal position purchasing rules: %w", err)
	}
	return &out, nil
}

func (r *BarterExchangeRepository) findPositionPurchasingConfigPostgres(ctx context.Context, integrationID, purchasingDomainID, sellingDomainID string) (*models.BarterPositionPurchasingConfig, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var out models.BarterPositionPurchasingConfig
	var outJSON []byte
	err := exec.QueryRow(ctx, `
		SELECT id, integration_id, purchasing_domain_id, selling_domain_id, enabled, rules, created_at, updated_at
		FROM barter_position_purchasing_configs
		WHERE integration_id = $1 AND purchasing_domain_id = $2 AND selling_domain_id = $3
	`, integrationID, purchasingDomainID, sellingDomainID).Scan(
		&out.ID, &out.IntegrationID, &out.PurchasingDomainID, &out.SellingDomainID, &out.Enabled, &outJSON, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find position purchasing config", err)
	}
	if err := json.Unmarshal(outJSON, &out.Rules); err != nil {
		return nil, fmt.Errorf("unmarshal position purchasing rules: %w", err)
	}
	return &out, nil
}

func (r *BarterExchangeRepository) upsertAutoCallInConfigPostgres(ctx context.Context, cfg *models.BarterAutoCallInConfig) (*models.BarterAutoCallInConfig, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(cfg.ID)
	if id == "" {
		id = uuid.NewString()
	}
	retriesJSON, err := json.Marshal(cfg.RetryIntervalsSeconds)
	if err != nil {
		return nil, fmt.Errorf("marshal retry intervals: %w", err)
	}
	now := time.Now().UTC()
	var out models.BarterAutoCallInConfig
	var outJSON []byte
	err = exec.QueryRow(ctx, `
		INSERT INTO barter_auto_call_in_configs (
			id, integration_id, domain_id, enabled, retry_intervals_seconds, max_retries, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (integration_id, domain_id) DO UPDATE SET
			enabled = EXCLUDED.enabled, retry_intervals_seconds = EXCLUDED.retry_intervals_seconds,
			max_retries = EXCLUDED.max_retries, updated_at = EXCLUDED.updated_at
		RETURNING id, integration_id, domain_id, enabled, retry_intervals_seconds, max_retries, created_at, updated_at
	`, id, cfg.IntegrationID, cfg.DomainID, cfg.Enabled, retriesJSON, cfg.MaxRetries, now, now).Scan(
		&out.ID, &out.IntegrationID, &out.DomainID, &out.Enabled, &outJSON, &out.MaxRetries, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("upsert auto call-in config", err)
	}
	if err := json.Unmarshal(outJSON, &out.RetryIntervalsSeconds); err != nil {
		return nil, fmt.Errorf("unmarshal retry intervals: %w", err)
	}
	return &out, nil
}

func (r *BarterExchangeRepository) findAutoCallInConfigPostgres(ctx context.Context, integrationID, domainID string) (*models.BarterAutoCallInConfig, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var out models.BarterAutoCallInConfig
	var outJSON []byte
	err := exec.QueryRow(ctx, `
		SELECT id, integration_id, domain_id, enabled, retry_intervals_seconds, max_retries, created_at, updated_at
		FROM barter_auto_call_in_configs WHERE integration_id = $1 AND domain_id = $2
	`, integrationID, domainID).Scan(
		&out.ID, &out.IntegrationID, &out.DomainID, &out.Enabled, &outJSON, &out.MaxRetries, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find auto call-in config", err)
	}
	if err := json.Unmarshal(outJSON, &out.RetryIntervalsSeconds); err != nil {
		return nil, fmt.Errorf("unmarshal retry intervals: %w", err)
	}
	return &out, nil
}

func scanExchange(row pgx.Row) (*models.BarterExchange, error) {
	var ex models.BarterExchange
	var retriesJSON []byte
	if err := row.Scan(
		&ex.ID, &ex.RequestingDomainID, &ex.PurchasingDomainID, &ex.IntegrationID,
		&ex.ParticipatingHolderID, &ex.ParticipatingWalletID, &ex.IntegratedWalletID,
		&ex.RequestedCustomValueID, &ex.RequestedAmount, &ex.ConvertedCustomValueID, &ex.ConvertedAmount,
		&ex.ConversionID, &ex.Status, &ex.PreparationTimeoutSeconds, &ex.PreparationStartedAt,
		&ex.PreparationCompletedAt, &ex.PreparationFailureReason, &ex.EffectiveTTLSeconds,
		&ex.ReadyAt, &ex.ExpiresAt, &ex.AutoCallInEnabled, &retriesJSON,
		&ex.MaxRetries, &ex.RetryAttemptCount, &ex.NextRetryAt, &ex.ExecutedAt,
		&ex.CancelledAt, &ex.ExpiredAt, &ex.CreatedAt, &ex.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if len(retriesJSON) > 0 {
		if err := json.Unmarshal(retriesJSON, &ex.RetryIntervalsSeconds); err != nil {
			return nil, fmt.Errorf("unmarshal retry_intervals_seconds: %w", err)
		}
	}
	return &ex, nil
}

func normalizePage(page, size int) (int, int, int) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	return page, size, (page - 1) * size
}
