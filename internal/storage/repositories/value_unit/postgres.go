package value_unit

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/dbs"
	"wallet-base/internal/storage/repositories"
)

func (r *ValueUnitRepository) savePostgres(ctx context.Context, dto SaveValueUnitDTO) (*models.ValueUnit, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(dto.ID)
	if id == "" {
		id = uuid.NewString()
	}
	status := dto.Status
	if status == "" {
		status = models.ValueUnitStatusActive
	}
	now := time.Now().UTC()

	var vu models.ValueUnit
	err := exec.QueryRow(ctx, `
		INSERT INTO value_units (id, code, name, category, symbol, decimals, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, code, name, category, symbol, decimals, status, created_at, updated_at, retired_at
	`, id, dto.Code, dto.Name, dto.Category, dto.Symbol, dto.Decimals, status, now, now).Scan(
		&vu.ID, &vu.Code, &vu.Name, &vu.Category, &vu.Symbol, &vu.Decimals, &vu.Status,
		&vu.CreatedAt, &vu.UpdatedAt, &vu.RetiredAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("save value unit", err)
	}
	return &vu, nil
}

func (r *ValueUnitRepository) findByIDPostgres(ctx context.Context, id string) (*models.ValueUnit, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var vu models.ValueUnit
	err := exec.QueryRow(ctx, `
		SELECT id, code, name, category, symbol, decimals, status, created_at, updated_at, retired_at
		FROM value_units WHERE id = $1
	`, id).Scan(
		&vu.ID, &vu.Code, &vu.Name, &vu.Category, &vu.Symbol, &vu.Decimals, &vu.Status,
		&vu.CreatedAt, &vu.UpdatedAt, &vu.RetiredAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find value unit by id", err)
	}
	return &vu, nil
}

func (r *ValueUnitRepository) findByCodePostgres(ctx context.Context, code string) (*models.ValueUnit, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var vu models.ValueUnit
	err := exec.QueryRow(ctx, `
		SELECT id, code, name, category, symbol, decimals, status, created_at, updated_at, retired_at
		FROM value_units WHERE UPPER(code) = UPPER($1)
	`, code).Scan(
		&vu.ID, &vu.Code, &vu.Name, &vu.Category, &vu.Symbol, &vu.Decimals, &vu.Status,
		&vu.CreatedAt, &vu.UpdatedAt, &vu.RetiredAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find value unit by code", err)
	}
	return &vu, nil
}

func (r *ValueUnitRepository) findByFilterPostgres(ctx context.Context, filter ValueUnitFilter) (*repositories.PaginationDTO[*models.ValueUnit], error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	size := filter.Size
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	offset := (page - 1) * size

	clauses := []string{"1=1"}
	args := make([]any, 0, 4)
	if filter.Category != nil {
		args = append(args, *filter.Category)
		clauses = append(clauses, fmt.Sprintf("category = $%d", len(args)))
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		clauses = append(clauses, fmt.Sprintf("status = $%d", len(args)))
	}

	where := strings.Join(clauses, " AND ")
	var total int64
	if err := exec.QueryRow(ctx, "SELECT COUNT(*) FROM value_units WHERE "+where, args...).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count value units", err)
	}

	args = append(args, size, offset)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT id, code, name, category, symbol, decimals, status, created_at, updated_at, retired_at
		FROM value_units
		WHERE %s
		ORDER BY code ASC
		LIMIT $%d OFFSET $%d
	`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, repositories.MapPGError("list value units", err)
	}
	defer rows.Close()

	items := make([]*models.ValueUnit, 0)
	for rows.Next() {
		var vu models.ValueUnit
		if err := rows.Scan(
			&vu.ID, &vu.Code, &vu.Name, &vu.Category, &vu.Symbol, &vu.Decimals, &vu.Status,
			&vu.CreatedAt, &vu.UpdatedAt, &vu.RetiredAt,
		); err != nil {
			return nil, repositories.MapPGError("scan value unit", err)
		}
		items = append(items, &vu)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate value units", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.ValueUnit]{
		Items: items,
		Meta: repositories.PaginationMeta{
			Total:      total,
			TotalPages: totalPages,
			Page:       page,
			Size:       size,
		},
	}, nil
}

func (r *ValueUnitRepository) updatePostgres(ctx context.Context, dto SaveValueUnitDTO) error {
	pool := r.driver.Postgres
	if pool == nil {
		return fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	tag, err := exec.Exec(ctx, `
		UPDATE value_units
		SET name = $2, symbol = $3, decimals = $4, updated_at = $5
		WHERE id = $1
	`, dto.ID, dto.Name, dto.Symbol, dto.Decimals, time.Now().UTC())
	if err != nil {
		return repositories.MapPGError("update value unit", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("update value unit: %w", models.ErrNotFound)
	}
	return nil
}

func (r *ValueUnitRepository) updateStatusPostgres(ctx context.Context, id string, status models.ValueUnitStatus) (*models.ValueUnit, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	now := time.Now().UTC()
	var retiredAt *time.Time
	if status == models.ValueUnitStatusRetired {
		retiredAt = &now
	}

	var vu models.ValueUnit
	err := exec.QueryRow(ctx, `
		UPDATE value_units
		SET status = $2, updated_at = $3, retired_at = COALESCE(retired_at, $4)
		WHERE id = $1
		RETURNING id, code, name, category, symbol, decimals, status, created_at, updated_at, retired_at
	`, id, status, now, retiredAt).Scan(
		&vu.ID, &vu.Code, &vu.Name, &vu.Category, &vu.Symbol, &vu.Decimals, &vu.Status,
		&vu.CreatedAt, &vu.UpdatedAt, &vu.RetiredAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("update value unit status", err)
	}
	return &vu, nil
}
