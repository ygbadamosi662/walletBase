package custom_value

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

func (r *CustomValueRepository) savePostgres(ctx context.Context, dto SaveCustomValueDTO) (*models.CustomValue, error) {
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
		status = models.CustomValueStatusActive
	}
	now := time.Now().UTC()

	var cv models.CustomValue
	err := exec.QueryRow(ctx, `
		INSERT INTO custom_values (
			id, creator_id, code, name, description,
			backing_value_unit_id, backing_amount, status, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, creator_id, code, name, description,
			backing_value_unit_id, backing_amount, status, invalidation_reason,
			created_at, updated_at, retired_at
	`, id, dto.CreatorID, dto.Code, dto.Name, dto.Description,
		dto.BackingValueUnitID, dto.BackingAmount, status, now, now).Scan(
		&cv.ID, &cv.CreatorID, &cv.Code, &cv.Name, &cv.Description,
		&cv.BackingValueUnitID, &cv.BackingAmount, &cv.Status, &cv.InvalidationReason,
		&cv.CreatedAt, &cv.UpdatedAt, &cv.RetiredAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("save custom value", err)
	}
	return &cv, nil
}

func (r *CustomValueRepository) findByIDPostgres(ctx context.Context, id string) (*models.CustomValue, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var cv models.CustomValue
	err := exec.QueryRow(ctx, `
		SELECT id, creator_id, code, name, description,
			backing_value_unit_id, backing_amount, status, invalidation_reason,
			created_at, updated_at, retired_at
		FROM custom_values WHERE id = $1
	`, id).Scan(
		&cv.ID, &cv.CreatorID, &cv.Code, &cv.Name, &cv.Description,
		&cv.BackingValueUnitID, &cv.BackingAmount, &cv.Status, &cv.InvalidationReason,
		&cv.CreatedAt, &cv.UpdatedAt, &cv.RetiredAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find custom value by id", err)
	}
	return &cv, nil
}

func (r *CustomValueRepository) findByFilterPostgres(ctx context.Context, filter CustomValueFilter) (*repositories.PaginationDTO[*models.CustomValue], error) {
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
	if strings.TrimSpace(filter.CreatorID) != "" {
		args = append(args, filter.CreatorID)
		clauses = append(clauses, fmt.Sprintf("creator_id = $%d", len(args)))
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		clauses = append(clauses, fmt.Sprintf("status = $%d", len(args)))
	}

	where := strings.Join(clauses, " AND ")
	var total int64
	if err := exec.QueryRow(ctx, "SELECT COUNT(*) FROM custom_values WHERE "+where, args...).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count custom values", err)
	}

	args = append(args, size, offset)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT id, creator_id, code, name, description,
			backing_value_unit_id, backing_amount, status, invalidation_reason,
			created_at, updated_at, retired_at
		FROM custom_values
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, repositories.MapPGError("list custom values", err)
	}
	defer rows.Close()

	items := make([]*models.CustomValue, 0)
	for rows.Next() {
		var cv models.CustomValue
		if err := rows.Scan(
			&cv.ID, &cv.CreatorID, &cv.Code, &cv.Name, &cv.Description,
			&cv.BackingValueUnitID, &cv.BackingAmount, &cv.Status, &cv.InvalidationReason,
			&cv.CreatedAt, &cv.UpdatedAt, &cv.RetiredAt,
		); err != nil {
			return nil, repositories.MapPGError("scan custom value", err)
		}
		items = append(items, &cv)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate custom values", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.CustomValue]{
		Items: items,
		Meta: repositories.PaginationMeta{
			Total:      total,
			TotalPages: totalPages,
			Page:       page,
			Size:       size,
		},
	}, nil
}

func (r *CustomValueRepository) updatePostgres(ctx context.Context, dto SaveCustomValueDTO) error {
	pool := r.driver.Postgres
	if pool == nil {
		return fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	tag, err := exec.Exec(ctx, `
		UPDATE custom_values
		SET name = $2, description = $3, updated_at = $4
		WHERE id = $1
	`, dto.ID, dto.Name, dto.Description, time.Now().UTC())
	if err != nil {
		return repositories.MapPGError("update custom value", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("update custom value: %w", models.ErrNotFound)
	}
	return nil
}

func (r *CustomValueRepository) updateStatusPostgres(ctx context.Context, id string, status models.CustomValueStatus, reason string) (*models.CustomValue, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	now := time.Now().UTC()
	var retiredAt *time.Time
	if status == models.CustomValueStatusRetired {
		retiredAt = &now
	}

	var cv models.CustomValue
	err := exec.QueryRow(ctx, `
		UPDATE custom_values
		SET status = $2, invalidation_reason = $3, updated_at = $4, retired_at = COALESCE(retired_at, $5)
		WHERE id = $1
		RETURNING id, creator_id, code, name, description,
			backing_value_unit_id, backing_amount, status, invalidation_reason,
			created_at, updated_at, retired_at
	`, id, status, reason, now, retiredAt).Scan(
		&cv.ID, &cv.CreatorID, &cv.Code, &cv.Name, &cv.Description,
		&cv.BackingValueUnitID, &cv.BackingAmount, &cv.Status, &cv.InvalidationReason,
		&cv.CreatedAt, &cv.UpdatedAt, &cv.RetiredAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("update custom value status", err)
	}
	return &cv, nil
}
