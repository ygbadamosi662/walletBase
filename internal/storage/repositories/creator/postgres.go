package creator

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

func (r *CreatorRepository) savePostgres(ctx context.Context, dto SaveCreatorDTO) (*models.Creator, error) {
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
		status = models.CreatorStatusActive
	}
	now := time.Now().UTC()

	var c models.Creator
	err := exec.QueryRow(ctx, `
		INSERT INTO creators (id, name, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, status, created_at, updated_at, deleted_at
	`, id, dto.Name, status, now, now).Scan(
		&c.ID, &c.Name, &c.Status, &c.CreatedAt, &c.UpdatedAt, &c.DeletedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("save creator", err)
	}
	return &c, nil
}

func (r *CreatorRepository) findByIDPostgres(ctx context.Context, id string) (*models.Creator, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var c models.Creator
	err := exec.QueryRow(ctx, `
		SELECT id, name, status, created_at, updated_at, deleted_at
		FROM creators
		WHERE id = $1 AND deleted_at IS NULL
	`, id).Scan(&c.ID, &c.Name, &c.Status, &c.CreatedAt, &c.UpdatedAt, &c.DeletedAt)
	if err != nil {
		return nil, repositories.MapPGError("find creator by id", err)
	}
	return &c, nil
}

func (r *CreatorRepository) findByFilterPostgres(ctx context.Context, filter CreatorFilter) (*repositories.PaginationDTO[*models.Creator], error) {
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

	where := "deleted_at IS NULL"
	args := make([]any, 0, 3)
	if filter.Status != nil {
		args = append(args, *filter.Status)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}

	var total int64
	if err := exec.QueryRow(ctx, "SELECT COUNT(*) FROM creators WHERE "+where, args...).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count creators", err)
	}

	args = append(args, size, offset)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT id, name, status, created_at, updated_at, deleted_at
		FROM creators
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, repositories.MapPGError("list creators", err)
	}
	defer rows.Close()

	items := make([]*models.Creator, 0)
	for rows.Next() {
		var c models.Creator
		if err := rows.Scan(&c.ID, &c.Name, &c.Status, &c.CreatedAt, &c.UpdatedAt, &c.DeletedAt); err != nil {
			return nil, repositories.MapPGError("scan creator", err)
		}
		items = append(items, &c)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate creators", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.Creator]{
		Items: items,
		Meta: repositories.PaginationMeta{
			Total:      total,
			TotalPages: totalPages,
			Page:       page,
			Size:       size,
		},
	}, nil
}

func (r *CreatorRepository) updatePostgres(ctx context.Context, dto SaveCreatorDTO) error {
	pool := r.driver.Postgres
	if pool == nil {
		return fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	tag, err := exec.Exec(ctx, `
		UPDATE creators
		SET name = $2, status = $3, updated_at = $4
		WHERE id = $1 AND deleted_at IS NULL
	`, dto.ID, dto.Name, dto.Status, time.Now().UTC())
	if err != nil {
		return repositories.MapPGError("update creator", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("update creator: %w", models.ErrNotFound)
	}
	return nil
}

func (r *CreatorRepository) deletePostgres(ctx context.Context, id string) error {
	pool := r.driver.Postgres
	if pool == nil {
		return fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	now := time.Now().UTC()
	tag, err := exec.Exec(ctx, `
		UPDATE creators
		SET status = $2, deleted_at = $3, updated_at = $3
		WHERE id = $1 AND deleted_at IS NULL
	`, id, models.CreatorStatusDeleted, now)
	if err != nil {
		return repositories.MapPGError("delete creator", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("delete creator: %w", models.ErrNotFound)
	}
	return nil
}
