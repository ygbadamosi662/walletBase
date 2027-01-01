package usage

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

func (r *UsageRepository) savePostgres(ctx context.Context, dto SaveUsageDTO) (*models.Usage, error) {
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
	ref := dto.Reference.Normalize()
	var refURL *string
	if ref.URL != "" {
		refURL = &ref.URL
	}

	row := exec.QueryRow(ctx, `
		INSERT INTO usages (
			id, domain_id, wallet_id, custom_value_id, quantity,
			reference_type, reference_id, reference_url, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, domain_id, wallet_id, custom_value_id, quantity,
			reference_type, reference_id, reference_url, created_at
	`, id, dto.DomainID, dto.WalletID, dto.CustomValueID, dto.Quantity,
		ref.Type, ref.ReferenceID, refURL, now)

	u, err := scanUsage(row)
	if err != nil {
		return nil, repositories.MapPGError("save usage", err)
	}
	return u, nil
}

func (r *UsageRepository) findByIDPostgres(ctx context.Context, id string) (*models.Usage, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	row := exec.QueryRow(ctx, `
		SELECT id, domain_id, wallet_id, custom_value_id, quantity,
			reference_type, reference_id, reference_url, created_at
		FROM usages WHERE id = $1
	`, id)

	u, err := scanUsage(row)
	if err != nil {
		return nil, repositories.MapPGError("find usage by id", err)
	}
	return u, nil
}

func (r *UsageRepository) findByFilterPostgres(ctx context.Context, filter UsageFilter) (*repositories.PaginationDTO[*models.Usage], error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	page, size, offset := normalizePage(filter.Page, filter.Size)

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
	if strings.TrimSpace(filter.ReferenceType) != "" {
		args = append(args, strings.ToLower(strings.TrimSpace(filter.ReferenceType)))
		clauses = append(clauses, fmt.Sprintf("reference_type = $%d", len(args)))
	}
	if strings.TrimSpace(filter.ReferenceID) != "" {
		args = append(args, strings.TrimSpace(filter.ReferenceID))
		clauses = append(clauses, fmt.Sprintf("reference_id = $%d", len(args)))
	}

	where := strings.Join(clauses, " AND ")
	var total int64
	if err := exec.QueryRow(ctx, "SELECT COUNT(*) FROM usages WHERE "+where, args...).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count usages", err)
	}

	args = append(args, size, offset)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT id, domain_id, wallet_id, custom_value_id, quantity,
			reference_type, reference_id, reference_url, created_at
		FROM usages
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, repositories.MapPGError("list usages", err)
	}
	defer rows.Close()

	items := make([]*models.Usage, 0)
	for rows.Next() {
		u, err := scanUsage(rows)
		if err != nil {
			return nil, repositories.MapPGError("scan usage", err)
		}
		items = append(items, u)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate usages", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.Usage]{
		Items: items,
		Meta: repositories.PaginationMeta{
			Total:      total,
			TotalPages: totalPages,
			Page:       page,
			Size:       size,
		},
	}, nil
}

func (r *UsageRepository) sumByWalletPostgres(ctx context.Context, walletID string) (decimal.Decimal, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return decimal.Zero, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var sum decimal.Decimal
	if err := exec.QueryRow(ctx, `SELECT COALESCE(SUM(quantity), 0) FROM usages WHERE wallet_id = $1`, walletID).Scan(&sum); err != nil {
		return decimal.Zero, repositories.MapPGError("sum usages by wallet", err)
	}
	return sum, nil
}

func (r *UsageRepository) findAccountingHistoryPostgres(ctx context.Context, filter AccountingFilter) (*repositories.PaginationDTO[*models.AccountingRecord], error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	page, size, offset := normalizePage(filter.Page, filter.Size)

	clauses := []string{"1=1"}
	args := make([]any, 0, 7)
	if strings.TrimSpace(filter.DomainID) != "" {
		args = append(args, filter.DomainID)
		clauses = append(clauses, fmt.Sprintf("domain_id = $%d", len(args)))
	}
	if strings.TrimSpace(filter.WalletID) != "" {
		args = append(args, filter.WalletID)
		clauses = append(clauses, fmt.Sprintf("wallet_id = $%d", len(args)))
	}
	if filter.RecordType != nil {
		args = append(args, string(*filter.RecordType))
		clauses = append(clauses, fmt.Sprintf("record_type = $%d", len(args)))
	}
	if strings.TrimSpace(filter.ReferenceType) != "" {
		args = append(args, strings.ToLower(strings.TrimSpace(filter.ReferenceType)))
		clauses = append(clauses, fmt.Sprintf("reference_type = $%d", len(args)))
	}
	if strings.TrimSpace(filter.ReferenceID) != "" {
		args = append(args, strings.TrimSpace(filter.ReferenceID))
		clauses = append(clauses, fmt.Sprintf("reference_id = $%d", len(args)))
	}

	where := strings.Join(clauses, " AND ")
	unionSQL := `
		SELECT 'position' AS record_type, id, domain_id, wallet_id, custom_value_id, quantity,
			settled::boolean AS settled, settled_at, reference_type, reference_id, reference_url, created_at
		FROM positions
		UNION ALL
		SELECT 'usage' AS record_type, id, domain_id, wallet_id, custom_value_id, quantity,
			NULL::boolean AS settled, NULL::timestamptz AS settled_at, reference_type, reference_id, reference_url, created_at
		FROM usages
	`

	var total int64
	if err := exec.QueryRow(ctx, fmt.Sprintf("SELECT COUNT(*) FROM (%s) AS ledger WHERE %s", unionSQL, where), args...).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count accounting history", err)
	}

	args = append(args, size, offset)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT record_type, id, domain_id, wallet_id, custom_value_id, quantity,
			settled, settled_at, reference_type, reference_id, reference_url, created_at
		FROM (%s) AS ledger
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, unionSQL, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, repositories.MapPGError("list accounting history", err)
	}
	defer rows.Close()

	items := make([]*models.AccountingRecord, 0)
	for rows.Next() {
		var rec models.AccountingRecord
		var refType, refID, refURL *string
		if err := rows.Scan(
			&rec.RecordType, &rec.ID, &rec.DomainID, &rec.WalletID, &rec.CustomValueID, &rec.Quantity,
			&rec.Settled, &rec.SettledAt, &refType, &refID, &refURL, &rec.CreatedAt,
		); err != nil {
			return nil, repositories.MapPGError("scan accounting record", err)
		}
		if refType != nil && refID != nil {
			ref := &models.TypedReference{Type: models.ReferenceType(*refType), ReferenceID: *refID}
			if refURL != nil {
				ref.URL = *refURL
			}
			rec.Reference = ref
		}
		items = append(items, &rec)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate accounting history", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.AccountingRecord]{
		Items: items,
		Meta: repositories.PaginationMeta{
			Total:      total,
			TotalPages: totalPages,
			Page:       page,
			Size:       size,
		},
	}, nil
}

func scanUsage(row pgx.Row) (*models.Usage, error) {
	var u models.Usage
	var refURL *string
	if err := row.Scan(
		&u.ID, &u.DomainID, &u.WalletID, &u.CustomValueID, &u.Quantity,
		&u.Reference.Type, &u.Reference.ReferenceID, &refURL, &u.CreatedAt,
	); err != nil {
		return nil, err
	}
	if refURL != nil {
		u.Reference.URL = *refURL
	}
	return &u, nil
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
