package conversion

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

func (r *ConversionRepository) saveWithTrialsPostgres(ctx context.Context, conv SaveConversionDTO, trials []SaveTrialDTO) (*models.Conversion, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(conv.ID)
	if id == "" {
		id = uuid.NewString()
	}
	prefs := conv.CapturedPreferences
	if prefs == nil {
		prefs = []string{}
	}
	prefsJSON, err := json.Marshal(prefs)
	if err != nil {
		return nil, fmt.Errorf("marshal captured preferences: %w", err)
	}
	now := time.Now().UTC()

	var srcBackingUnit, destBackingUnit *string
	if conv.SourceBackingValueUnitID != "" {
		s := conv.SourceBackingValueUnitID
		srcBackingUnit = &s
	}
	if conv.DestBackingValueUnitID != "" {
		s := conv.DestBackingValueUnitID
		destBackingUnit = &s
	}

	row := exec.QueryRow(ctx, `
		INSERT INTO conversions (
			id, creator_id, source_type, source_id, source_code, source_amount,
			destination_type, destination_id, destination_code, destination_amount,
			source_backing_value_unit_id, source_backing_amount,
			dest_backing_value_unit_id, dest_backing_amount,
			domain_context_id, captured_preferences, provider_used, applied_rate,
			provider_rate_timestamp, status, failure_reason, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10,
			$11, $12,
			$13, $14,
			$15, $16, $17, $18,
			$19, $20, $21, $22
		)
		RETURNING id, creator_id, source_type, source_id, source_code, source_amount,
			destination_type, destination_id, destination_code, destination_amount,
			source_backing_value_unit_id, source_backing_amount,
			dest_backing_value_unit_id, dest_backing_amount,
			domain_context_id, captured_preferences, provider_used, applied_rate,
			provider_rate_timestamp, status, failure_reason, created_at
	`, id, conv.CreatorID, conv.SourceType, conv.SourceID, conv.SourceCode, conv.SourceAmount,
		conv.DestinationType, conv.DestinationID, conv.DestinationCode, conv.DestinationAmount,
		srcBackingUnit, conv.SourceBackingAmount,
		destBackingUnit, conv.DestBackingAmount,
		conv.DomainContextID, prefsJSON, conv.ProviderUsed, conv.AppliedRate,
		conv.ProviderRateTimestamp, conv.Status, conv.FailureReason, now)

	saved, err := scanConversion(row)
	if err != nil {
		return nil, repositories.MapPGError("save conversion", err)
	}

	savedTrials := make([]models.ConversionProviderTrial, 0, len(trials))
	for _, t := range trials {
		tid := strings.TrimSpace(t.ID)
		if tid == "" {
			tid = uuid.NewString()
		}
		meta := t.ResponseMetadata
		if len(meta) == 0 {
			meta = []byte("{}")
		}
		ts := t.TrialTimestamp
		if ts.IsZero() {
			ts = now
		}

		tRow := exec.QueryRow(ctx, `
			INSERT INTO conversion_provider_trials (
				id, conversion_id, provider_code, preference_order, outcome,
				failure_reason, returned_rate, provider_rate_timestamp, response_metadata, trial_timestamp
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id, conversion_id, provider_code, preference_order, outcome,
				failure_reason, returned_rate, provider_rate_timestamp, response_metadata, trial_timestamp
		`, tid, saved.ID, t.ProviderCode, t.PreferenceOrder, t.Outcome,
			t.FailureReason, t.ReturnedRate, t.ProviderRateTimestamp, meta, ts)

		st, err := scanTrial(tRow)
		if err != nil {
			return nil, repositories.MapPGError("save conversion trial", err)
		}
		savedTrials = append(savedTrials, *st)
	}
	saved.Trials = savedTrials
	return saved, nil
}

func (r *ConversionRepository) findByIDPostgres(ctx context.Context, id string) (*models.Conversion, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	row := exec.QueryRow(ctx, `
		SELECT id, creator_id, source_type, source_id, source_code, source_amount,
			destination_type, destination_id, destination_code, destination_amount,
			source_backing_value_unit_id, source_backing_amount,
			dest_backing_value_unit_id, dest_backing_amount,
			domain_context_id, captured_preferences, provider_used, applied_rate,
			provider_rate_timestamp, status, failure_reason, created_at
		FROM conversions WHERE id = $1
	`, id)

	conv, err := scanConversion(row)
	if err != nil {
		return nil, repositories.MapPGError("find conversion by id", err)
	}
	trials, err := r.findTrialsByConversionIDPostgres(ctx, conv.ID)
	if err != nil {
		return nil, err
	}
	conv.Trials = trials
	return conv, nil
}

func (r *ConversionRepository) findByFilterPostgres(ctx context.Context, filter ConversionFilter) (*repositories.PaginationDTO[*models.Conversion], error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	page, size, offset := normalizePage(filter.Page, filter.Size)

	clauses := []string{"1=1"}
	args := make([]any, 0, 7)
	if strings.TrimSpace(filter.CreatorID) != "" {
		args = append(args, filter.CreatorID)
		clauses = append(clauses, fmt.Sprintf("creator_id = $%d", len(args)))
	}
	if strings.TrimSpace(filter.DomainContextID) != "" {
		args = append(args, filter.DomainContextID)
		clauses = append(clauses, fmt.Sprintf("domain_context_id = $%d", len(args)))
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		clauses = append(clauses, fmt.Sprintf("status = $%d", len(args)))
	}
	if strings.TrimSpace(filter.SourceID) != "" {
		args = append(args, filter.SourceID)
		clauses = append(clauses, fmt.Sprintf("source_id = $%d", len(args)))
	}
	if strings.TrimSpace(filter.DestinationID) != "" {
		args = append(args, filter.DestinationID)
		clauses = append(clauses, fmt.Sprintf("destination_id = $%d", len(args)))
	}

	where := strings.Join(clauses, " AND ")
	var total int64
	if err := exec.QueryRow(ctx, "SELECT COUNT(*) FROM conversions WHERE "+where, args...).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count conversions", err)
	}

	args = append(args, size, offset)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT id, creator_id, source_type, source_id, source_code, source_amount,
			destination_type, destination_id, destination_code, destination_amount,
			source_backing_value_unit_id, source_backing_amount,
			dest_backing_value_unit_id, dest_backing_amount,
			domain_context_id, captured_preferences, provider_used, applied_rate,
			provider_rate_timestamp, status, failure_reason, created_at
		FROM conversions
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, repositories.MapPGError("list conversions", err)
	}
	defer rows.Close()

	items := make([]*models.Conversion, 0)
	for rows.Next() {
		c, err := scanConversion(rows)
		if err != nil {
			return nil, repositories.MapPGError("scan conversion", err)
		}
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate conversions", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.Conversion]{
		Items: items,
		Meta: repositories.PaginationMeta{
			Total:      total,
			TotalPages: totalPages,
			Page:       page,
			Size:       size,
		},
	}, nil
}

func (r *ConversionRepository) findTrialsByConversionIDPostgres(ctx context.Context, conversionID string) ([]models.ConversionProviderTrial, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	rows, err := exec.Query(ctx, `
		SELECT id, conversion_id, provider_code, preference_order, outcome,
			failure_reason, returned_rate, provider_rate_timestamp, response_metadata, trial_timestamp
		FROM conversion_provider_trials
		WHERE conversion_id = $1
		ORDER BY preference_order ASC
	`, conversionID)
	if err != nil {
		return nil, repositories.MapPGError("find conversion trials", err)
	}
	defer rows.Close()

	out := make([]models.ConversionProviderTrial, 0)
	for rows.Next() {
		t, err := scanTrial(rows)
		if err != nil {
			return nil, repositories.MapPGError("scan conversion trial", err)
		}
		out = append(out, *t)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate conversion trials", err)
	}
	return out, nil
}

func (r *ConversionRepository) findTrialsByFilterPostgres(ctx context.Context, filter TrialFilter) (*repositories.PaginationDTO[*models.ConversionProviderTrial], error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	page, size, offset := normalizePage(filter.Page, filter.Size)

	clauses := []string{"1=1"}
	args := make([]any, 0, 4)
	if strings.TrimSpace(filter.ProviderCode) != "" {
		args = append(args, strings.ToLower(strings.TrimSpace(filter.ProviderCode)))
		clauses = append(clauses, fmt.Sprintf("provider_code = $%d", len(args)))
	}
	if strings.TrimSpace(filter.ConversionID) != "" {
		args = append(args, strings.TrimSpace(filter.ConversionID))
		clauses = append(clauses, fmt.Sprintf("conversion_id = $%d", len(args)))
	}

	where := strings.Join(clauses, " AND ")
	var total int64
	if err := exec.QueryRow(ctx, "SELECT COUNT(*) FROM conversion_provider_trials WHERE "+where, args...).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count conversion trials", err)
	}

	args = append(args, size, offset)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT id, conversion_id, provider_code, preference_order, outcome,
			failure_reason, returned_rate, provider_rate_timestamp, response_metadata, trial_timestamp
		FROM conversion_provider_trials
		WHERE %s
		ORDER BY trial_timestamp DESC
		LIMIT $%d OFFSET $%d
	`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, repositories.MapPGError("list conversion trials", err)
	}
	defer rows.Close()

	items := make([]*models.ConversionProviderTrial, 0)
	for rows.Next() {
		t, err := scanTrial(rows)
		if err != nil {
			return nil, repositories.MapPGError("scan conversion trial", err)
		}
		items = append(items, t)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate conversion trials", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.ConversionProviderTrial]{
		Items: items,
		Meta: repositories.PaginationMeta{
			Total:      total,
			TotalPages: totalPages,
			Page:       page,
			Size:       size,
		},
	}, nil
}

func (r *ConversionRepository) getProviderPerformancePostgres(ctx context.Context, providerCode string) ([]models.ProviderPerformance, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	where := "1=1"
	var args []any
	if strings.TrimSpace(providerCode) != "" {
		args = append(args, strings.ToLower(strings.TrimSpace(providerCode)))
		where = "provider_code = $1"
	}

	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT
			provider_code,
			COUNT(*) AS total_trials,
			COUNT(*) FILTER (WHERE outcome = 'succeeded') AS succeeded_trials,
			COUNT(*) FILTER (WHERE outcome = 'failed') AS failed_trials,
			MAX(trial_timestamp) AS last_trial_at
		FROM conversion_provider_trials
		WHERE %s
		GROUP BY provider_code
		ORDER BY provider_code ASC
	`, where), args...)
	if err != nil {
		return nil, repositories.MapPGError("get provider performance", err)
	}
	defer rows.Close()

	out := make([]models.ProviderPerformance, 0)
	for rows.Next() {
		var p models.ProviderPerformance
		if err := rows.Scan(&p.ProviderCode, &p.TotalTrials, &p.SucceededTrials, &p.FailedTrials, &p.LastTrialAt); err != nil {
			return nil, repositories.MapPGError("scan provider performance", err)
		}
		if p.TotalTrials > 0 {
			p.SuccessRate = float64(p.SucceededTrials) / float64(p.TotalTrials)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate provider performance", err)
	}
	return out, nil
}

func (r *ConversionRepository) upsertProviderPostgres(ctx context.Context, dto SaveProviderDTO) (*models.ConversionProvider, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(dto.ID)
	if id == "" {
		id = uuid.NewString()
	}
	code := strings.ToLower(strings.TrimSpace(dto.Code))
	now := time.Now().UTC()

	var p models.ConversionProvider
	err := exec.QueryRow(ctx, `
		INSERT INTO conversion_providers (id, code, name, supported, max_rate_age_seconds, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (code) DO UPDATE SET
			name = EXCLUDED.name,
			supported = EXCLUDED.supported,
			max_rate_age_seconds = EXCLUDED.max_rate_age_seconds,
			updated_at = EXCLUDED.updated_at
		RETURNING id, code, name, supported, max_rate_age_seconds, created_at, updated_at
	`, id, code, dto.Name, dto.Supported, dto.MaxRateAgeSeconds, now, now).Scan(
		&p.ID, &p.Code, &p.Name, &p.Supported, &p.MaxRateAgeSeconds, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("upsert conversion provider", err)
	}
	return &p, nil
}

func (r *ConversionRepository) findProviderByCodePostgres(ctx context.Context, code string) (*models.ConversionProvider, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var p models.ConversionProvider
	err := exec.QueryRow(ctx, `
		SELECT id, code, name, supported, max_rate_age_seconds, created_at, updated_at
		FROM conversion_providers WHERE code = $1
	`, strings.ToLower(strings.TrimSpace(code))).Scan(
		&p.ID, &p.Code, &p.Name, &p.Supported, &p.MaxRateAgeSeconds, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find conversion provider", err)
	}
	return &p, nil
}

func (r *ConversionRepository) listProvidersPostgres(ctx context.Context, supportedOnly bool) ([]models.ConversionProvider, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	query := `SELECT id, code, name, supported, max_rate_age_seconds, created_at, updated_at FROM conversion_providers`
	if supportedOnly {
		query += ` WHERE supported = TRUE`
	}
	query += ` ORDER BY code ASC`

	rows, err := exec.Query(ctx, query)
	if err != nil {
		return nil, repositories.MapPGError("list conversion providers", err)
	}
	defer rows.Close()

	out := make([]models.ConversionProvider, 0)
	for rows.Next() {
		var p models.ConversionProvider
		if err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.Supported, &p.MaxRateAgeSeconds, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, repositories.MapPGError("scan conversion provider", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate conversion providers", err)
	}
	return out, nil
}

func (r *ConversionRepository) setProviderSupportedPostgres(ctx context.Context, code string, supported bool) (*models.ConversionProvider, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var p models.ConversionProvider
	err := exec.QueryRow(ctx, `
		UPDATE conversion_providers
		SET supported = $2, updated_at = $3
		WHERE code = $1
		RETURNING id, code, name, supported, max_rate_age_seconds, created_at, updated_at
	`, strings.ToLower(strings.TrimSpace(code)), supported, time.Now().UTC()).Scan(
		&p.ID, &p.Code, &p.Name, &p.Supported, &p.MaxRateAgeSeconds, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("set provider supported", err)
	}
	return &p, nil
}

func (r *ConversionRepository) getPlatformPreferencesPostgres(ctx context.Context) ([]string, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	rows, err := exec.Query(ctx, `SELECT provider_code FROM platform_conversion_preferences ORDER BY position ASC`)
	if err != nil {
		return nil, repositories.MapPGError("get platform preferences", err)
	}
	defer rows.Close()

	out := make([]string, 0)
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, repositories.MapPGError("scan platform preference", err)
		}
		out = append(out, code)
	}
	return out, rows.Err()
}

func (r *ConversionRepository) replacePlatformPreferencesPostgres(ctx context.Context, providerCodes []string) error {
	pool := r.driver.Postgres
	if pool == nil {
		return fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	if _, err := exec.Exec(ctx, `DELETE FROM platform_conversion_preferences`); err != nil {
		return repositories.MapPGError("clear platform preferences", err)
	}
	for i, code := range providerCodes {
		if _, err := exec.Exec(ctx, `
			INSERT INTO platform_conversion_preferences (position, provider_code) VALUES ($1, $2)
		`, i+1, strings.ToLower(strings.TrimSpace(code))); err != nil {
			return repositories.MapPGError("insert platform preference", err)
		}
	}
	return nil
}

func (r *ConversionRepository) getDomainPreferencesPostgres(ctx context.Context, domainID string) ([]string, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	rows, err := exec.Query(ctx, `
		SELECT provider_code FROM domain_conversion_preferences
		WHERE domain_id = $1 ORDER BY position ASC
	`, domainID)
	if err != nil {
		return nil, repositories.MapPGError("get domain preferences", err)
	}
	defer rows.Close()

	out := make([]string, 0)
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, repositories.MapPGError("scan domain preference", err)
		}
		out = append(out, code)
	}
	return out, rows.Err()
}

func (r *ConversionRepository) replaceDomainPreferencesPostgres(ctx context.Context, domainID string, providerCodes []string) error {
	pool := r.driver.Postgres
	if pool == nil {
		return fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	if _, err := exec.Exec(ctx, `DELETE FROM domain_conversion_preferences WHERE domain_id = $1`, domainID); err != nil {
		return repositories.MapPGError("clear domain preferences", err)
	}
	for i, code := range providerCodes {
		if _, err := exec.Exec(ctx, `
			INSERT INTO domain_conversion_preferences (domain_id, position, provider_code) VALUES ($1, $2, $3)
		`, domainID, i+1, strings.ToLower(strings.TrimSpace(code))); err != nil {
			return repositories.MapPGError("insert domain preference", err)
		}
	}
	return nil
}

func scanConversion(row pgx.Row) (*models.Conversion, error) {
	var c models.Conversion
	var srcBackingUnit, destBackingUnit *string
	var prefsJSON []byte
	if err := row.Scan(
		&c.ID, &c.CreatorID, &c.SourceType, &c.SourceID, &c.SourceCode, &c.SourceAmount,
		&c.DestinationType, &c.DestinationID, &c.DestinationCode, &c.DestinationAmount,
		&srcBackingUnit, &c.SourceBackingAmount,
		&destBackingUnit, &c.DestBackingAmount,
		&c.DomainContextID, &prefsJSON, &c.ProviderUsed, &c.AppliedRate,
		&c.ProviderRateTimestamp, &c.Status, &c.FailureReason, &c.CreatedAt,
	); err != nil {
		return nil, err
	}
	if srcBackingUnit != nil {
		c.SourceBackingValueUnitID = *srcBackingUnit
	}
	if destBackingUnit != nil {
		c.DestBackingValueUnitID = *destBackingUnit
	}
	if len(prefsJSON) > 0 {
		if err := json.Unmarshal(prefsJSON, &c.CapturedPreferences); err != nil {
			return nil, fmt.Errorf("unmarshal captured_preferences: %w", err)
		}
	}
	if c.CapturedPreferences == nil {
		c.CapturedPreferences = []string{}
	}
	return &c, nil
}

func scanTrial(row pgx.Row) (*models.ConversionProviderTrial, error) {
	var t models.ConversionProviderTrial
	if err := row.Scan(
		&t.ID, &t.ConversionID, &t.ProviderCode, &t.PreferenceOrder, &t.Outcome,
		&t.FailureReason, &t.ReturnedRate, &t.ProviderRateTimestamp, &t.ResponseMetadata, &t.TrialTimestamp,
	); err != nil {
		return nil, err
	}
	return &t, nil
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
