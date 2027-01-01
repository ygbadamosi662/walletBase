package wallet

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/dbs"
	"wallet-base/internal/storage/repositories"
)

func (r *WalletRepository) savePostgres(ctx context.Context, dto SaveWalletDTO) (*models.Wallet, error) {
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
		status = models.WalletStatusActive
	}
	now := time.Now().UTC()

	var w models.Wallet
	err := exec.QueryRow(ctx, `
		INSERT INTO wallets (id, domain_id, owner_type, owner_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, domain_id, owner_type, owner_id, status, created_at, updated_at, closed_at
	`, id, dto.DomainID, dto.OwnerType, dto.OwnerID, status, now, now).Scan(
		&w.ID, &w.DomainID, &w.OwnerType, &w.OwnerID, &w.Status,
		&w.CreatedAt, &w.UpdatedAt, &w.ClosedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("save wallet", err)
	}
	return &w, nil
}

func (r *WalletRepository) findByIDPostgres(ctx context.Context, id string) (*models.Wallet, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var w models.Wallet
	err := exec.QueryRow(ctx, `
		SELECT id, domain_id, owner_type, owner_id, status, created_at, updated_at, closed_at
		FROM wallets WHERE id = $1
	`, id).Scan(
		&w.ID, &w.DomainID, &w.OwnerType, &w.OwnerID, &w.Status,
		&w.CreatedAt, &w.UpdatedAt, &w.ClosedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find wallet by id", err)
	}
	return &w, nil
}

func (r *WalletRepository) findByOwnerPostgres(ctx context.Context, domainID string, ownerType models.WalletOwnerType, ownerID string) (*models.Wallet, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var w models.Wallet
	err := exec.QueryRow(ctx, `
		SELECT id, domain_id, owner_type, owner_id, status, created_at, updated_at, closed_at
		FROM wallets
		WHERE domain_id = $1 AND owner_type = $2 AND owner_id = $3
	`, domainID, ownerType, ownerID).Scan(
		&w.ID, &w.DomainID, &w.OwnerType, &w.OwnerID, &w.Status,
		&w.CreatedAt, &w.UpdatedAt, &w.ClosedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find wallet by owner", err)
	}
	return &w, nil
}

func (r *WalletRepository) findByFilterPostgres(ctx context.Context, filter WalletFilter) (*repositories.PaginationDTO[*models.Wallet], error) {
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
	args := make([]any, 0, 12)
	if strings.TrimSpace(filter.DomainID) != "" {
		args = append(args, filter.DomainID)
		clauses = append(clauses, fmt.Sprintf("domain_id = $%d", len(args)))
	}
	if filter.OwnerType != nil {
		args = append(args, *filter.OwnerType)
		clauses = append(clauses, fmt.Sprintf("owner_type = $%d", len(args)))
	}
	if strings.TrimSpace(filter.OwnerID) != "" {
		args = append(args, filter.OwnerID)
		clauses = append(clauses, fmt.Sprintf("owner_id = $%d", len(args)))
	}
	if len(filter.OwnerIDs) > 0 {
		args = append(args, filter.OwnerIDs)
		clauses = append(clauses, fmt.Sprintf("owner_id = ANY($%d)", len(args)))
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		clauses = append(clauses, fmt.Sprintf("status = $%d", len(args)))
	}
	if filter.CreatedAfter != nil {
		args = append(args, *filter.CreatedAfter)
		clauses = append(clauses, fmt.Sprintf("created_at >= $%d", len(args)))
	}
	if filter.CreatedBefore != nil {
		args = append(args, *filter.CreatedBefore)
		clauses = append(clauses, fmt.Sprintf("created_at <= $%d", len(args)))
	}
	if filter.UpdatedAfter != nil {
		args = append(args, *filter.UpdatedAfter)
		clauses = append(clauses, fmt.Sprintf("updated_at >= $%d", len(args)))
	}
	if filter.UpdatedBefore != nil {
		args = append(args, *filter.UpdatedBefore)
		clauses = append(clauses, fmt.Sprintf("updated_at <= $%d", len(args)))
	}
	const balanceExpr = "(COALESCE((SELECT SUM(quantity) FROM positions p WHERE p.wallet_id = wallets.id), 0) - COALESCE((SELECT SUM(quantity) FROM usages u WHERE u.wallet_id = wallets.id), 0) - COALESCE((SELECT SUM(amount) FROM wallet_balance_locks l WHERE l.wallet_id = wallets.id AND l.status = 'active'), 0))"
	if filter.MinBalance != nil {
		args = append(args, *filter.MinBalance)
		clauses = append(clauses, fmt.Sprintf("%s >= $%d", balanceExpr, len(args)))
	}
	if filter.MaxBalance != nil {
		args = append(args, *filter.MaxBalance)
		clauses = append(clauses, fmt.Sprintf("%s <= $%d", balanceExpr, len(args)))
	}

	where := strings.Join(clauses, " AND ")
	var total int64
	if err := exec.QueryRow(ctx, "SELECT COUNT(*) FROM wallets WHERE "+where, args...).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count wallets", err)
	}

	args = append(args, size, offset)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT id, domain_id, owner_type, owner_id, status, created_at, updated_at, closed_at
		FROM wallets
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, repositories.MapPGError("list wallets", err)
	}
	defer rows.Close()

	items := make([]*models.Wallet, 0)
	for rows.Next() {
		var w models.Wallet
		if err := rows.Scan(
			&w.ID, &w.DomainID, &w.OwnerType, &w.OwnerID, &w.Status,
			&w.CreatedAt, &w.UpdatedAt, &w.ClosedAt,
		); err != nil {
			return nil, repositories.MapPGError("scan wallet", err)
		}
		items = append(items, &w)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate wallets", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.Wallet]{
		Items: items,
		Meta: repositories.PaginationMeta{
			Total:      total,
			TotalPages: totalPages,
			Page:       page,
			Size:       size,
		},
	}, nil
}

func (r *WalletRepository) updateStatusPostgres(ctx context.Context, id string, status models.WalletStatus) (*models.Wallet, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	now := time.Now().UTC()
	var closedAt *time.Time
	if status == models.WalletStatusClosed {
		closedAt = &now
	}

	var w models.Wallet
	err := exec.QueryRow(ctx, `
		UPDATE wallets
		SET status = $2, updated_at = $3, closed_at = COALESCE(closed_at, $4)
		WHERE id = $1
		RETURNING id, domain_id, owner_type, owner_id, status, created_at, updated_at, closed_at
	`, id, status, now, closedAt).Scan(
		&w.ID, &w.DomainID, &w.OwnerType, &w.OwnerID, &w.Status,
		&w.CreatedAt, &w.UpdatedAt, &w.ClosedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("update wallet status", err)
	}
	return &w, nil
}

func (r *WalletRepository) lockForUpdatePostgres(ctx context.Context, id string) (*models.Wallet, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var w models.Wallet
	err := exec.QueryRow(ctx, `
		SELECT id, domain_id, owner_type, owner_id, status, created_at, updated_at, closed_at
		FROM wallets WHERE id = $1
		FOR UPDATE
	`, id).Scan(
		&w.ID, &w.DomainID, &w.OwnerType, &w.OwnerID, &w.Status,
		&w.CreatedAt, &w.UpdatedAt, &w.ClosedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("lock wallet for update", err)
	}
	return &w, nil
}

// getWalletBalancePostgres computes Sum(Positions) - Sum(Usages) - Sum(ActiveLocks) for a wallet.
func (r *WalletRepository) getWalletBalancePostgres(ctx context.Context, walletID string) (decimal.Decimal, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return decimal.Zero, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var posSum, useSum, lockSum decimal.Decimal
	if err := exec.QueryRow(ctx, `
		SELECT
			COALESCE((SELECT SUM(quantity) FROM positions WHERE wallet_id = $1), 0),
			COALESCE((SELECT SUM(quantity) FROM usages WHERE wallet_id = $1), 0),
			COALESCE((SELECT SUM(amount) FROM wallet_balance_locks WHERE wallet_id = $1 AND status = 'active'), 0)
	`, walletID).Scan(&posSum, &useSum, &lockSum); err != nil {
		return decimal.Zero, repositories.MapPGError("get wallet balance", err)
	}
	return posSum.Sub(useSum).Sub(lockSum), nil
}

// getDomainAggregateBalancePostgres computes Sum(Positions) - Sum(Usages) across all wallets in a domain.
func (r *WalletRepository) getDomainAggregateBalancePostgres(ctx context.Context, domainID string) (decimal.Decimal, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return decimal.Zero, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var posSum, useSum decimal.Decimal
	if err := exec.QueryRow(ctx, `
		SELECT
			COALESCE((SELECT SUM(quantity) FROM positions WHERE domain_id = $1), 0),
			COALESCE((SELECT SUM(quantity) FROM usages WHERE domain_id = $1), 0)
	`, domainID).Scan(&posSum, &useSum); err != nil {
		return decimal.Zero, repositories.MapPGError("get domain aggregate balance", err)
	}
	return posSum.Sub(useSum), nil
}
