package audit_event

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

func (r *AuditEventRepository) savePostgres(ctx context.Context, dto SaveAuditEventDTO) (*models.AuditEvent, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(dto.ID)
	if id == "" {
		id = uuid.NewString()
	}
	meta := dto.Metadata
	if len(meta) == 0 {
		meta = []byte("{}")
	}
	now := time.Now().UTC()

	var ev models.AuditEvent
	err := exec.QueryRow(ctx, `
		INSERT INTO audit_events (
			id, creator_id, domain_id, resource_type, resource_id,
			operation, actor_type, actor_id, metadata, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, creator_id, domain_id, resource_type, resource_id,
			operation, actor_type, actor_id, metadata, created_at
	`, id, dto.CreatorID, dto.DomainID, dto.ResourceType, dto.ResourceID,
		dto.Operation, dto.ActorType, dto.ActorID, meta, now).Scan(
		&ev.ID, &ev.CreatorID, &ev.DomainID, &ev.ResourceType, &ev.ResourceID,
		&ev.Operation, &ev.ActorType, &ev.ActorID, &ev.Metadata, &ev.CreatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("save audit event", err)
	}
	return &ev, nil
}

func (r *AuditEventRepository) findByIDPostgres(ctx context.Context, id string) (*models.AuditEvent, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var ev models.AuditEvent
	err := exec.QueryRow(ctx, `
		SELECT id, creator_id, domain_id, resource_type, resource_id,
			operation, actor_type, actor_id, metadata, created_at
		FROM audit_events WHERE id = $1
	`, id).Scan(
		&ev.ID, &ev.CreatorID, &ev.DomainID, &ev.ResourceType, &ev.ResourceID,
		&ev.Operation, &ev.ActorType, &ev.ActorID, &ev.Metadata, &ev.CreatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find audit event by id", err)
	}
	return &ev, nil
}

func (r *AuditEventRepository) findByFilterPostgres(ctx context.Context, filter AuditEventFilter) (*repositories.PaginationDTO[*models.AuditEvent], error) {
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
	args := make([]any, 0, 7)
	addClause := func(col, val string) {
		if strings.TrimSpace(val) != "" {
			args = append(args, val)
			clauses = append(clauses, fmt.Sprintf("%s = $%d", col, len(args)))
		}
	}
	addClause("creator_id", filter.CreatorID)
	addClause("domain_id", filter.DomainID)
	addClause("resource_type", filter.ResourceType)
	addClause("resource_id", filter.ResourceID)
	addClause("operation", filter.Operation)

	where := strings.Join(clauses, " AND ")
	var total int64
	if err := exec.QueryRow(ctx, "SELECT COUNT(*) FROM audit_events WHERE "+where, args...).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count audit events", err)
	}

	args = append(args, size, offset)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT id, creator_id, domain_id, resource_type, resource_id,
			operation, actor_type, actor_id, metadata, created_at
		FROM audit_events
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, repositories.MapPGError("list audit events", err)
	}
	defer rows.Close()

	items := make([]*models.AuditEvent, 0)
	for rows.Next() {
		var ev models.AuditEvent
		if err := rows.Scan(
			&ev.ID, &ev.CreatorID, &ev.DomainID, &ev.ResourceType, &ev.ResourceID,
			&ev.Operation, &ev.ActorType, &ev.ActorID, &ev.Metadata, &ev.CreatedAt,
		); err != nil {
			return nil, repositories.MapPGError("scan audit event", err)
		}
		items = append(items, &ev)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate audit events", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.AuditEvent]{
		Items: items,
		Meta: repositories.PaginationMeta{
			Total:      total,
			TotalPages: totalPages,
			Page:       page,
			Size:       size,
		},
	}, nil
}
