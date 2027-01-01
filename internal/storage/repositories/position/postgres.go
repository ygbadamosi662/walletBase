package position

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/dbs"
	"wallet-base/internal/storage/repositories"
)

func (r *PositionRepository) savePostgres(ctx context.Context, dto SavePositionDTO) (*models.Position, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(dto.ID)
	if id == "" {
		id = uuid.NewString()
	}
	now := time.Now().UTC()

	var refType, refID, refURL *string
	if dto.Reference != nil {
		n := dto.Reference.Normalize()
		rt := string(n.Type)
		refType = &rt
		refID = &n.ReferenceID
		if n.URL != "" {
			refURL = &n.URL
		}
	}

	row := exec.QueryRow(ctx, `
		INSERT INTO positions (
			id, domain_id, wallet_id, custom_value_id, quantity,
			settled, reference_type, reference_id, reference_url, created_at
		) VALUES ($1, $2, $3, $4, $5, FALSE, $6, $7, $8, $9)
		RETURNING id, domain_id, wallet_id, custom_value_id, quantity,
			settled, settled_at, reference_type, reference_id, reference_url, created_at
	`, id, dto.DomainID, dto.WalletID, dto.CustomValueID, dto.Quantity,
		refType, refID, refURL, now)

	p, err := scanPosition(row)
	if err != nil {
		return nil, repositories.MapPGError("save position", err)
	}
	return p, nil
}

func (r *PositionRepository) findByIDPostgres(ctx context.Context, id string) (*models.Position, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	row := exec.QueryRow(ctx, `
		SELECT id, domain_id, wallet_id, custom_value_id, quantity,
			settled, settled_at, reference_type, reference_id, reference_url, created_at
		FROM positions WHERE id = $1
	`, id)

	p, err := scanPosition(row)
	if err != nil {
		return nil, repositories.MapPGError("find position by id", err)
	}
	return p, nil
}

func (r *PositionRepository) markSettledPostgres(ctx context.Context, id string) (*models.Position, bool, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, false, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	existing, err := r.findByIDPostgres(ctx, id)
	if err != nil {
		return nil, false, err
	}
	if existing.Settled {
		return existing, true, nil
	}

	now := time.Now().UTC()
	row := exec.QueryRow(ctx, `
		UPDATE positions
		SET settled = TRUE, settled_at = COALESCE(settled_at, $2)
		WHERE id = $1
		RETURNING id, domain_id, wallet_id, custom_value_id, quantity,
			settled, settled_at, reference_type, reference_id, reference_url, created_at
	`, id, now)

	updated, err := scanPosition(row)
	if err != nil {
		return nil, false, repositories.MapPGError("mark position settled", err)
	}
	return updated, false, nil
}

func (r *PositionRepository) findByFilterPostgres(ctx context.Context, filter PositionFilter) (*repositories.PaginationDTO[*models.Position], error) {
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

	where, args := buildWhere(filter)

	var total int64
	if err := exec.QueryRow(ctx, "SELECT COUNT(*) FROM positions WHERE "+where, args...).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count positions", err)
	}

	args = append(args, size, offset)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT id, domain_id, wallet_id, custom_value_id, quantity,
			settled, settled_at, reference_type, reference_id, reference_url, created_at
		FROM positions
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, repositories.MapPGError("list positions", err)
	}
	defer rows.Close()

	items, err := scanPositionRows(rows)
	if err != nil {
		return nil, err
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.Position]{
		Items: items,
		Meta: repositories.PaginationMeta{
			Total:      total,
			TotalPages: totalPages,
			Page:       page,
			Size:       size,
		},
	}, nil
}

func (r *PositionRepository) findAllByFilterPostgres(ctx context.Context, filter PositionFilter) ([]*models.Position, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	where, args := buildWhere(filter)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT id, domain_id, wallet_id, custom_value_id, quantity,
			settled, settled_at, reference_type, reference_id, reference_url, created_at
		FROM positions
		WHERE %s
		ORDER BY created_at ASC
	`, where), args...)
	if err != nil {
		return nil, repositories.MapPGError("find all positions by filter", err)
	}
	defer rows.Close()

	return scanPositionRows(rows)
}

func (r *PositionRepository) sumByWalletPostgres(ctx context.Context, walletID string) (decimal.Decimal, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return decimal.Zero, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var sum decimal.Decimal
	if err := exec.QueryRow(ctx, `SELECT COALESCE(SUM(quantity), 0) FROM positions WHERE wallet_id = $1`, walletID).Scan(&sum); err != nil {
		return decimal.Zero, repositories.MapPGError("sum positions by wallet", err)
	}
	return sum, nil
}

func buildWhere(filter PositionFilter) (string, []any) {
	clauses := []string{"1=1"}
	args := make([]any, 0, 6)
	if strings.TrimSpace(filter.DomainID) != "" {
		args = append(args, filter.DomainID)
		clauses = append(clauses, fmt.Sprintf("domain_id = $%d", len(args)))
	}
	if strings.TrimSpace(filter.WalletID) != "" {
		args = append(args, filter.WalletID)
		clauses = append(clauses, fmt.Sprintf("wallet_id = $%d", len(args)))
	}
	if len(filter.WalletIDs) > 0 {
		args = append(args, filter.WalletIDs)
		clauses = append(clauses, fmt.Sprintf("wallet_id = ANY($%d)", len(args)))
	}
	if filter.Settled != nil {
		args = append(args, *filter.Settled)
		clauses = append(clauses, fmt.Sprintf("settled = $%d", len(args)))
	}
	if strings.TrimSpace(filter.ReferenceType) != "" {
		args = append(args, strings.ToLower(strings.TrimSpace(filter.ReferenceType)))
		clauses = append(clauses, fmt.Sprintf("reference_type = $%d", len(args)))
	}
	if strings.TrimSpace(filter.ReferenceID) != "" {
		args = append(args, strings.TrimSpace(filter.ReferenceID))
		clauses = append(clauses, fmt.Sprintf("reference_id = $%d", len(args)))
	}
	return strings.Join(clauses, " AND "), args
}

func scanPosition(row pgx.Row) (*models.Position, error) {
	var p models.Position
	var refType, refID, refURL *string
	if err := row.Scan(
		&p.ID, &p.DomainID, &p.WalletID, &p.CustomValueID, &p.Quantity,
		&p.Settled, &p.SettledAt, &refType, &refID, &refURL, &p.CreatedAt,
	); err != nil {
		return nil, err
	}
	if refType != nil && refID != nil {
		ref := &models.TypedReference{
			Type:        models.ReferenceType(*refType),
			ReferenceID: *refID,
		}
		if refURL != nil {
			ref.URL = *refURL
		}
		p.Reference = ref
	}
	return &p, nil
}

func scanPositionRows(rows pgx.Rows) ([]*models.Position, error) {
	items := make([]*models.Position, 0)
	for rows.Next() {
		p, err := scanPosition(rows)
		if err != nil {
			return nil, repositories.MapPGError("scan position", err)
		}
		items = append(items, p)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate positions", err)
	}
	return items, nil
}
