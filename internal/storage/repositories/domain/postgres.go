package domain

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

func (r *DomainRepository) savePostgres(ctx context.Context, dto SaveDomainDTO) (*models.Domain, error) {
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
		status = models.DomainStatusActive
	}
	now := time.Now().UTC()

	var d models.Domain
	err := exec.QueryRow(ctx, `
		INSERT INTO domains (
			id, creator_id, custom_value_id, name, description, status, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, creator_id, custom_value_id, name, description,
			status, invalidation_reason, created_at, updated_at, retired_at
	`, id, dto.CreatorID, dto.CustomValueID, dto.Name, dto.Description, status, now, now).Scan(
		&d.ID, &d.CreatorID, &d.CustomValueID, &d.Name, &d.Description,
		&d.Status, &d.InvalidationReason, &d.CreatedAt, &d.UpdatedAt, &d.RetiredAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("save domain", err)
	}
	return &d, nil
}

func (r *DomainRepository) findByIDPostgres(ctx context.Context, id string) (*models.Domain, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var d models.Domain
	err := exec.QueryRow(ctx, `
		SELECT id, creator_id, custom_value_id, name, description,
			status, invalidation_reason, created_at, updated_at, retired_at
		FROM domains WHERE id = $1
	`, id).Scan(
		&d.ID, &d.CreatorID, &d.CustomValueID, &d.Name, &d.Description,
		&d.Status, &d.InvalidationReason, &d.CreatedAt, &d.UpdatedAt, &d.RetiredAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find domain by id", err)
	}
	return &d, nil
}

func (r *DomainRepository) findByCustomValueIDPostgres(ctx context.Context, customValueID string) (*models.Domain, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var d models.Domain
	err := exec.QueryRow(ctx, `
		SELECT id, creator_id, custom_value_id, name, description,
			status, invalidation_reason, created_at, updated_at, retired_at
		FROM domains WHERE custom_value_id = $1
	`, customValueID).Scan(
		&d.ID, &d.CreatorID, &d.CustomValueID, &d.Name, &d.Description,
		&d.Status, &d.InvalidationReason, &d.CreatedAt, &d.UpdatedAt, &d.RetiredAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find domain by custom value id", err)
	}
	return &d, nil
}

func (r *DomainRepository) findByFilterPostgres(ctx context.Context, filter DomainFilter) (*repositories.PaginationDTO[*models.Domain], error) {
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
	if err := exec.QueryRow(ctx, "SELECT COUNT(*) FROM domains WHERE "+where, args...).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count domains", err)
	}

	args = append(args, size, offset)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT id, creator_id, custom_value_id, name, description,
			status, invalidation_reason, created_at, updated_at, retired_at
		FROM domains
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, repositories.MapPGError("list domains", err)
	}
	defer rows.Close()

	items := make([]*models.Domain, 0)
	for rows.Next() {
		var d models.Domain
		if err := rows.Scan(
			&d.ID, &d.CreatorID, &d.CustomValueID, &d.Name, &d.Description,
			&d.Status, &d.InvalidationReason, &d.CreatedAt, &d.UpdatedAt, &d.RetiredAt,
		); err != nil {
			return nil, repositories.MapPGError("scan domain", err)
		}
		items = append(items, &d)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate domains", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.Domain]{
		Items: items,
		Meta: repositories.PaginationMeta{
			Total:      total,
			TotalPages: totalPages,
			Page:       page,
			Size:       size,
		},
	}, nil
}

func (r *DomainRepository) updatePostgres(ctx context.Context, dto SaveDomainDTO) error {
	pool := r.driver.Postgres
	if pool == nil {
		return fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	tag, err := exec.Exec(ctx, `
		UPDATE domains
		SET name = $2, description = $3, updated_at = $4
		WHERE id = $1
	`, dto.ID, dto.Name, dto.Description, time.Now().UTC())
	if err != nil {
		return repositories.MapPGError("update domain", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("update domain: %w", models.ErrNotFound)
	}
	return nil
}

func (r *DomainRepository) updateStatusPostgres(ctx context.Context, id string, status models.DomainStatus, reason string) (*models.Domain, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	now := time.Now().UTC()
	var retiredAt *time.Time
	if status == models.DomainStatusRetired {
		retiredAt = &now
	}

	var d models.Domain
	err := exec.QueryRow(ctx, `
		UPDATE domains
		SET status = $2, invalidation_reason = $3, updated_at = $4, retired_at = COALESCE(retired_at, $5)
		WHERE id = $1
		RETURNING id, creator_id, custom_value_id, name, description,
			status, invalidation_reason, created_at, updated_at, retired_at
	`, id, status, reason, now, retiredAt).Scan(
		&d.ID, &d.CreatorID, &d.CustomValueID, &d.Name, &d.Description,
		&d.Status, &d.InvalidationReason, &d.CreatedAt, &d.UpdatedAt, &d.RetiredAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("update domain status", err)
	}
	return &d, nil
}
