package localization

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

func (r *LocalizationRepository) saveIntegrationPostgres(ctx context.Context, dto SaveIntegrationDTO) (*models.LocalizationIntegration, error) {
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
	var accAAt, accBAt *time.Time
	if dto.AcceptedByA {
		accAAt = &now
	}
	if dto.AcceptedByB {
		accBAt = &now
	}

	row := exec.QueryRow(ctx, `
		INSERT INTO localization_integrations (
			id, domain_a_id, domain_b_id, onboard_id, allow_a_to_b, allow_b_to_a,
			a_to_b_allow_prepaid, a_to_b_allow_postpaid, a_to_b_min_postpaid, a_to_b_max_postpaid,
			b_to_a_allow_prepaid, b_to_a_allow_postpaid, b_to_a_min_postpaid, b_to_a_max_postpaid,
			status, accepted_by_a, accepted_by_b, accepted_a_at, accepted_b_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10,
			$11, $12, $13, $14,
			$15, $16, $17, $18, $19, $20, $21
		)
		RETURNING id, domain_a_id, domain_b_id, onboard_id, allow_a_to_b, allow_b_to_a,
			a_to_b_allow_prepaid, a_to_b_allow_postpaid, a_to_b_min_postpaid, a_to_b_max_postpaid,
			b_to_a_allow_prepaid, b_to_a_allow_postpaid, b_to_a_min_postpaid, b_to_a_max_postpaid,
			status, accepted_by_a, accepted_by_b, accepted_a_at, accepted_b_at,
			termination_proposed_by_a, termination_proposed_by_b, last_reactivated_at,
			terminated_at, completed_at, created_at, updated_at
	`, id, dto.DomainAID, dto.DomainBID, dto.OnboardID, dto.AllowAToB, dto.AllowBToA,
		dto.Terms.AToB.AllowPrepaid, dto.Terms.AToB.AllowPostpaid, dto.Terms.AToB.MinPostpaidPurchase, dto.Terms.AToB.MaxOutstandingPostpaid,
		dto.Terms.BToA.AllowPrepaid, dto.Terms.BToA.AllowPostpaid, dto.Terms.BToA.MinPostpaidPurchase, dto.Terms.BToA.MaxOutstandingPostpaid,
		dto.Status, dto.AcceptedByA, dto.AcceptedByB, accAAt, accBAt, now, now)

	integ, err := scanIntegration(row)
	if err != nil {
		return nil, repositories.MapPGError("save localization integration", err)
	}
	return integ, nil
}

func (r *LocalizationRepository) findIntegrationByIDPostgres(ctx context.Context, id string) (*models.LocalizationIntegration, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	row := exec.QueryRow(ctx, `
		SELECT id, domain_a_id, domain_b_id, onboard_id, allow_a_to_b, allow_b_to_a,
			a_to_b_allow_prepaid, a_to_b_allow_postpaid, a_to_b_min_postpaid, a_to_b_max_postpaid,
			b_to_a_allow_prepaid, b_to_a_allow_postpaid, b_to_a_min_postpaid, b_to_a_max_postpaid,
			status, accepted_by_a, accepted_by_b, accepted_a_at, accepted_b_at,
			termination_proposed_by_a, termination_proposed_by_b, last_reactivated_at,
			terminated_at, completed_at, created_at, updated_at
		FROM localization_integrations WHERE id = $1
	`, id)

	integ, err := scanIntegration(row)
	if err != nil {
		return nil, repositories.MapPGError("find localization integration", err)
	}
	return integ, nil
}

func (r *LocalizationRepository) lockIntegrationForUpdatePostgres(ctx context.Context, id string) (*models.LocalizationIntegration, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	row := exec.QueryRow(ctx, `
		SELECT id, domain_a_id, domain_b_id, onboard_id, allow_a_to_b, allow_b_to_a,
			a_to_b_allow_prepaid, a_to_b_allow_postpaid, a_to_b_min_postpaid, a_to_b_max_postpaid,
			b_to_a_allow_prepaid, b_to_a_allow_postpaid, b_to_a_min_postpaid, b_to_a_max_postpaid,
			status, accepted_by_a, accepted_by_b, accepted_a_at, accepted_b_at,
			termination_proposed_by_a, termination_proposed_by_b, last_reactivated_at,
			terminated_at, completed_at, created_at, updated_at
		FROM localization_integrations WHERE id = $1
		FOR UPDATE
	`, id)

	integ, err := scanIntegration(row)
	if err != nil {
		return nil, repositories.MapPGError("lock localization integration", err)
	}
	return integ, nil
}

func (r *LocalizationRepository) findIntegrationsByFilterPostgres(ctx context.Context, filter IntegrationFilter) (*repositories.PaginationDTO[*models.LocalizationIntegration], error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	page, size, offset := normalizePage(filter.Page, filter.Size)

	clauses := []string{"1=1"}
	args := make([]any, 0, 4)
	if strings.TrimSpace(filter.DomainID) != "" {
		args = append(args, filter.DomainID)
		clauses = append(clauses, fmt.Sprintf("(domain_a_id = $%d OR domain_b_id = $%d)", len(args), len(args)))
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		clauses = append(clauses, fmt.Sprintf("status = $%d", len(args)))
	}

	where := strings.Join(clauses, " AND ")
	var total int64
	if err := exec.QueryRow(ctx, "SELECT COUNT(*) FROM localization_integrations WHERE "+where, args...).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count localization integrations", err)
	}

	args = append(args, size, offset)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT id, domain_a_id, domain_b_id, onboard_id, allow_a_to_b, allow_b_to_a,
			a_to_b_allow_prepaid, a_to_b_allow_postpaid, a_to_b_min_postpaid, a_to_b_max_postpaid,
			b_to_a_allow_prepaid, b_to_a_allow_postpaid, b_to_a_min_postpaid, b_to_a_max_postpaid,
			status, accepted_by_a, accepted_by_b, accepted_a_at, accepted_b_at,
			termination_proposed_by_a, termination_proposed_by_b, last_reactivated_at,
			terminated_at, completed_at, created_at, updated_at
		FROM localization_integrations
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, repositories.MapPGError("list localization integrations", err)
	}
	defer rows.Close()

	items := make([]*models.LocalizationIntegration, 0)
	for rows.Next() {
		integ, err := scanIntegration(rows)
		if err != nil {
			return nil, repositories.MapPGError("scan localization integration", err)
		}
		items = append(items, integ)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate localization integrations", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.LocalizationIntegration]{
		Items: items,
		Meta: repositories.PaginationMeta{
			Total: total, TotalPages: totalPages, Page: page, Size: size,
		},
	}, nil
}

func (r *LocalizationRepository) updateIntegrationPostgres(ctx context.Context, integ *models.LocalizationIntegration) (*models.LocalizationIntegration, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	now := time.Now().UTC()
	row := exec.QueryRow(ctx, `
		UPDATE localization_integrations
		SET onboard_id = $2,
			allow_a_to_b = $3, allow_b_to_a = $4,
			a_to_b_allow_prepaid = $5, a_to_b_allow_postpaid = $6, a_to_b_min_postpaid = $7, a_to_b_max_postpaid = $8,
			b_to_a_allow_prepaid = $9, b_to_a_allow_postpaid = $10, b_to_a_min_postpaid = $11, b_to_a_max_postpaid = $12,
			status = $13,
			accepted_by_a = $14, accepted_by_b = $15, accepted_a_at = $16, accepted_b_at = $17,
			termination_proposed_by_a = $18, termination_proposed_by_b = $19,
			last_reactivated_at = $20, terminated_at = $21, completed_at = $22, updated_at = $23
		WHERE id = $1
		RETURNING id, domain_a_id, domain_b_id, onboard_id, allow_a_to_b, allow_b_to_a,
			a_to_b_allow_prepaid, a_to_b_allow_postpaid, a_to_b_min_postpaid, a_to_b_max_postpaid,
			b_to_a_allow_prepaid, b_to_a_allow_postpaid, b_to_a_min_postpaid, b_to_a_max_postpaid,
			status, accepted_by_a, accepted_by_b, accepted_a_at, accepted_b_at,
			termination_proposed_by_a, termination_proposed_by_b, last_reactivated_at,
			terminated_at, completed_at, created_at, updated_at
	`, integ.ID, integ.OnboardID,
		integ.AllowAToB, integ.AllowBToA,
		integ.Terms.AToB.AllowPrepaid, integ.Terms.AToB.AllowPostpaid, integ.Terms.AToB.MinPostpaidPurchase, integ.Terms.AToB.MaxOutstandingPostpaid,
		integ.Terms.BToA.AllowPrepaid, integ.Terms.BToA.AllowPostpaid, integ.Terms.BToA.MinPostpaidPurchase, integ.Terms.BToA.MaxOutstandingPostpaid,
		integ.Status,
		integ.AcceptedByA, integ.AcceptedByB, integ.AcceptedAAt, integ.AcceptedBAt,
		integ.TerminationProposedByA, integ.TerminationProposedByB,
		integ.LastReactivatedAt, integ.TerminatedAt, integ.CompletedAt, now)

	updated, err := scanIntegration(row)
	if err != nil {
		return nil, repositories.MapPGError("update localization integration", err)
	}
	return updated, nil
}

func (r *LocalizationRepository) saveAmendmentPostgres(ctx context.Context, am *models.LocalizationAmendment) (*models.LocalizationAmendment, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(am.ID)
	if id == "" {
		id = uuid.NewString()
	}
	now := time.Now().UTC()
	row := exec.QueryRow(ctx, `
		INSERT INTO localization_amendments (
			id, integration_id, proposed_by_domain_id,
			a_to_b_allow_prepaid, a_to_b_allow_postpaid, a_to_b_min_postpaid, a_to_b_max_postpaid,
			b_to_a_allow_prepaid, b_to_a_allow_postpaid, b_to_a_min_postpaid, b_to_a_max_postpaid,
			accepted_by_a, accepted_by_b, status, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id, integration_id, proposed_by_domain_id,
			a_to_b_allow_prepaid, a_to_b_allow_postpaid, a_to_b_min_postpaid, a_to_b_max_postpaid,
			b_to_a_allow_prepaid, b_to_a_allow_postpaid, b_to_a_min_postpaid, b_to_a_max_postpaid,
			accepted_by_a, accepted_by_b, status, created_at, updated_at
	`, id, am.IntegrationID, am.ProposedByDomainID,
		am.Terms.AToB.AllowPrepaid, am.Terms.AToB.AllowPostpaid, am.Terms.AToB.MinPostpaidPurchase, am.Terms.AToB.MaxOutstandingPostpaid,
		am.Terms.BToA.AllowPrepaid, am.Terms.BToA.AllowPostpaid, am.Terms.BToA.MinPostpaidPurchase, am.Terms.BToA.MaxOutstandingPostpaid,
		am.AcceptedByA, am.AcceptedByB, am.Status, now, now)

	saved, err := scanAmendment(row)
	if err != nil {
		return nil, repositories.MapPGError("save localization amendment", err)
	}
	return saved, nil
}

func (r *LocalizationRepository) findAmendmentByIDPostgres(ctx context.Context, id string) (*models.LocalizationAmendment, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	row := exec.QueryRow(ctx, `
		SELECT id, integration_id, proposed_by_domain_id,
			a_to_b_allow_prepaid, a_to_b_allow_postpaid, a_to_b_min_postpaid, a_to_b_max_postpaid,
			b_to_a_allow_prepaid, b_to_a_allow_postpaid, b_to_a_min_postpaid, b_to_a_max_postpaid,
			accepted_by_a, accepted_by_b, status, created_at, updated_at
		FROM localization_amendments WHERE id = $1
	`, id)

	am, err := scanAmendment(row)
	if err != nil {
		return nil, repositories.MapPGError("find localization amendment", err)
	}
	return am, nil
}

func (r *LocalizationRepository) updateAmendmentPostgres(ctx context.Context, am *models.LocalizationAmendment) (*models.LocalizationAmendment, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	row := exec.QueryRow(ctx, `
		UPDATE localization_amendments
		SET accepted_by_a = $2, accepted_by_b = $3, status = $4, updated_at = $5
		WHERE id = $1
		RETURNING id, integration_id, proposed_by_domain_id,
			a_to_b_allow_prepaid, a_to_b_allow_postpaid, a_to_b_min_postpaid, a_to_b_max_postpaid,
			b_to_a_allow_prepaid, b_to_a_allow_postpaid, b_to_a_min_postpaid, b_to_a_max_postpaid,
			accepted_by_a, accepted_by_b, status, created_at, updated_at
	`, am.ID, am.AcceptedByA, am.AcceptedByB, am.Status, time.Now().UTC())

	updated, err := scanAmendment(row)
	if err != nil {
		return nil, repositories.MapPGError("update localization amendment", err)
	}
	return updated, nil
}

func (r *LocalizationRepository) saveOnboardPostgres(ctx context.Context, ob *models.LocalizationOnboard) (*models.LocalizationOnboard, error) {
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

	var out models.LocalizationOnboard
	err := exec.QueryRow(ctx, `
		INSERT INTO localization_onboards (id, domain_id, name, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, domain_id, name, description, created_at, updated_at
	`, id, ob.DomainID, ob.Name, ob.Description, now, now).Scan(
		&out.ID, &out.DomainID, &out.Name, &out.Description, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("save localization onboard", err)
	}
	return &out, nil
}

func (r *LocalizationRepository) findOnboardByIDPostgres(ctx context.Context, id string) (*models.LocalizationOnboard, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var out models.LocalizationOnboard
	err := exec.QueryRow(ctx, `
		SELECT id, domain_id, name, description, created_at, updated_at
		FROM localization_onboards WHERE id = $1
	`, id).Scan(&out.ID, &out.DomainID, &out.Name, &out.Description, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return nil, repositories.MapPGError("find localization onboard", err)
	}
	return &out, nil
}

func (r *LocalizationRepository) listOnboardsByDomainPostgres(ctx context.Context, domainID string, page, size int) (*repositories.PaginationDTO[*models.LocalizationOnboard], error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	page, size, offset := normalizePage(page, size)
	var total int64
	if err := exec.QueryRow(ctx, `SELECT COUNT(*) FROM localization_onboards WHERE domain_id = $1`, domainID).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count localization onboards", err)
	}

	rows, err := exec.Query(ctx, `
		SELECT id, domain_id, name, description, created_at, updated_at
		FROM localization_onboards
		WHERE domain_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, domainID, size, offset)
	if err != nil {
		return nil, repositories.MapPGError("list localization onboards", err)
	}
	defer rows.Close()

	items := make([]*models.LocalizationOnboard, 0)
	for rows.Next() {
		var ob models.LocalizationOnboard
		if err := rows.Scan(&ob.ID, &ob.DomainID, &ob.Name, &ob.Description, &ob.CreatedAt, &ob.UpdatedAt); err != nil {
			return nil, repositories.MapPGError("scan localization onboard", err)
		}
		items = append(items, &ob)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate localization onboards", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.LocalizationOnboard]{
		Items: items,
		Meta:  repositories.PaginationMeta{Total: total, TotalPages: totalPages, Page: page, Size: size},
	}, nil
}

func (r *LocalizationRepository) addOnboardMemberPostgres(ctx context.Context, m *models.LocalizationOnboardMember) (*models.LocalizationOnboardMember, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(m.ID)
	if id == "" {
		id = uuid.NewString()
	}
	now := time.Now().UTC()

	var out models.LocalizationOnboardMember
	err := exec.QueryRow(ctx, `
		INSERT INTO localization_onboard_members (id, onboard_id, wallet_id, holder_id, added_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (onboard_id, wallet_id) DO UPDATE SET holder_id = EXCLUDED.holder_id
		RETURNING id, onboard_id, wallet_id, holder_id, added_at
	`, id, m.OnboardID, m.WalletID, m.HolderID, now).Scan(
		&out.ID, &out.OnboardID, &out.WalletID, &out.HolderID, &out.AddedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("add onboard member", err)
	}
	return &out, nil
}

func (r *LocalizationRepository) removeOnboardMemberPostgres(ctx context.Context, onboardID, walletID string) error {
	pool := r.driver.Postgres
	if pool == nil {
		return fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	tag, err := exec.Exec(ctx, `
		DELETE FROM localization_onboard_members WHERE onboard_id = $1 AND wallet_id = $2
	`, onboardID, walletID)
	if err != nil {
		return repositories.MapPGError("remove onboard member", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("remove onboard member: %w", models.ErrNotFound)
	}
	return nil
}

func (r *LocalizationRepository) isWalletMemberOfOnboardPostgres(ctx context.Context, onboardID, walletID string) (bool, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return false, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var exists bool
	if err := exec.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM localization_onboard_members WHERE onboard_id = $1 AND wallet_id = $2)
	`, onboardID, walletID).Scan(&exists); err != nil {
		return false, repositories.MapPGError("check wallet onboard membership", err)
	}
	return exists, nil
}

func (r *LocalizationRepository) isHolderMemberOfOnboardPostgres(ctx context.Context, onboardID, holderID string) (bool, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return false, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var exists bool
	if err := exec.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM localization_onboard_members WHERE onboard_id = $1 AND holder_id = $2)
	`, onboardID, holderID).Scan(&exists); err != nil {
		return false, repositories.MapPGError("check holder onboard membership", err)
	}
	return exists, nil
}

func (r *LocalizationRepository) listOnboardMembersPostgres(ctx context.Context, onboardID, holderID string, page, size int) (*repositories.PaginationDTO[*models.LocalizationOnboardMember], error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	page, size, offset := normalizePage(page, size)
	clauses := []string{"onboard_id = $1"}
	args := []any{onboardID}
	if strings.TrimSpace(holderID) != "" {
		args = append(args, strings.TrimSpace(holderID))
		clauses = append(clauses, fmt.Sprintf("holder_id = $%d", len(args)))
	}
	where := strings.Join(clauses, " AND ")

	var total int64
	if err := exec.QueryRow(ctx, "SELECT COUNT(*) FROM localization_onboard_members WHERE "+where, args...).Scan(&total); err != nil {
		return nil, repositories.MapPGError("count onboard members", err)
	}

	args = append(args, size, offset)
	rows, err := exec.Query(ctx, fmt.Sprintf(`
		SELECT id, onboard_id, wallet_id, holder_id, added_at
		FROM localization_onboard_members
		WHERE %s
		ORDER BY added_at DESC
		LIMIT $%d OFFSET $%d
	`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, repositories.MapPGError("list onboard members", err)
	}
	defer rows.Close()

	items := make([]*models.LocalizationOnboardMember, 0)
	for rows.Next() {
		var m models.LocalizationOnboardMember
		if err := rows.Scan(&m.ID, &m.OnboardID, &m.WalletID, &m.HolderID, &m.AddedAt); err != nil {
			return nil, repositories.MapPGError("scan onboard member", err)
		}
		items = append(items, &m)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate onboard members", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &repositories.PaginationDTO[*models.LocalizationOnboardMember]{
		Items: items,
		Meta:  repositories.PaginationMeta{Total: total, TotalPages: totalPages, Page: page, Size: size},
	}, nil
}

func (r *LocalizationRepository) upsertPurchasingConfigPostgres(ctx context.Context, cfg *models.LocalizationPurchasingConfig) (*models.LocalizationPurchasingConfig, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(cfg.ID)
	if id == "" {
		id = uuid.NewString()
	}
	now := time.Now().UTC()

	var out models.LocalizationPurchasingConfig
	err := exec.QueryRow(ctx, `
		INSERT INTO localization_purchasing_configs (
			id, integration_id, purchasing_domain_id, selling_domain_id,
			auto_postpaid_enabled, replenish_amount, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (integration_id, purchasing_domain_id, selling_domain_id) DO UPDATE SET
			auto_postpaid_enabled = EXCLUDED.auto_postpaid_enabled,
			replenish_amount = EXCLUDED.replenish_amount,
			updated_at = EXCLUDED.updated_at
		RETURNING id, integration_id, purchasing_domain_id, selling_domain_id,
			auto_postpaid_enabled, replenish_amount, created_at, updated_at
	`, id, cfg.IntegrationID, cfg.PurchasingDomainID, cfg.SellingDomainID,
		cfg.AutoPostpaidEnabled, cfg.ReplenishAmount, now, now).Scan(
		&out.ID, &out.IntegrationID, &out.PurchasingDomainID, &out.SellingDomainID,
		&out.AutoPostpaidEnabled, &out.ReplenishAmount, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("upsert purchasing config", err)
	}
	return &out, nil
}

func (r *LocalizationRepository) findPurchasingConfigPostgres(ctx context.Context, integrationID, purchasingDomainID, sellingDomainID string) (*models.LocalizationPurchasingConfig, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var out models.LocalizationPurchasingConfig
	err := exec.QueryRow(ctx, `
		SELECT id, integration_id, purchasing_domain_id, selling_domain_id,
			auto_postpaid_enabled, replenish_amount, created_at, updated_at
		FROM localization_purchasing_configs
		WHERE integration_id = $1 AND purchasing_domain_id = $2 AND selling_domain_id = $3
	`, integrationID, purchasingDomainID, sellingDomainID).Scan(
		&out.ID, &out.IntegrationID, &out.PurchasingDomainID, &out.SellingDomainID,
		&out.AutoPostpaidEnabled, &out.ReplenishAmount, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find purchasing config", err)
	}
	return &out, nil
}

func (r *LocalizationRepository) savePurchasePostgres(ctx context.Context, p *models.LocalizationPurchase) (*models.LocalizationPurchase, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	id := strings.TrimSpace(p.ID)
	if id == "" {
		id = uuid.NewString()
	}
	now := time.Now().UTC()

	var out models.LocalizationPurchase
	err := exec.QueryRow(ctx, `
		INSERT INTO localization_purchases (
			id, integration_id, purchasing_domain_id, selling_domain_id,
			integrated_wallet_id, position_id, arrangement, quantity, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, integration_id, purchasing_domain_id, selling_domain_id,
			integrated_wallet_id, position_id, arrangement, quantity, created_at
	`, id, p.IntegrationID, p.PurchasingDomainID, p.SellingDomainID,
		p.IntegratedWalletID, p.PositionID, p.Arrangement, p.Quantity, now).Scan(
		&out.ID, &out.IntegrationID, &out.PurchasingDomainID, &out.SellingDomainID,
		&out.IntegratedWalletID, &out.PositionID, &out.Arrangement, &out.Quantity, &out.CreatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("save localization purchase", err)
	}
	return &out, nil
}

func (r *LocalizationRepository) getOutstandingPostpaidAmountPostgres(ctx context.Context, integrationID, purchasingDomainID, sellingDomainID string) (decimal.Decimal, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return decimal.Zero, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var sum decimal.Decimal
	if err := exec.QueryRow(ctx, `
		SELECT COALESCE(SUM(lp.quantity), 0)
		FROM localization_purchases lp
		JOIN positions p ON p.id = lp.position_id
		WHERE lp.integration_id = $1
		  AND lp.purchasing_domain_id = $2
		  AND lp.selling_domain_id = $3
		  AND lp.arrangement = 'postpaid'
		  AND p.settled = FALSE
	`, integrationID, purchasingDomainID, sellingDomainID).Scan(&sum); err != nil {
		return decimal.Zero, repositories.MapPGError("get outstanding postpaid amount", err)
	}
	return sum, nil
}

func (r *LocalizationRepository) hasUnsettledPostpaidPurchasesPostgres(ctx context.Context, integrationID string) (bool, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return false, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var exists bool
	if err := exec.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM localization_purchases lp
			JOIN positions p ON p.id = lp.position_id
			WHERE lp.integration_id = $1
			  AND lp.arrangement = 'postpaid'
			  AND p.settled = FALSE
		)
	`, integrationID).Scan(&exists); err != nil {
		return false, repositories.MapPGError("check unsettled postpaid purchases", err)
	}
	return exists, nil
}

func scanIntegration(row pgx.Row) (*models.LocalizationIntegration, error) {
	var i models.LocalizationIntegration
	err := row.Scan(
		&i.ID, &i.DomainAID, &i.DomainBID, &i.OnboardID, &i.AllowAToB, &i.AllowBToA,
		&i.Terms.AToB.AllowPrepaid, &i.Terms.AToB.AllowPostpaid, &i.Terms.AToB.MinPostpaidPurchase, &i.Terms.AToB.MaxOutstandingPostpaid,
		&i.Terms.BToA.AllowPrepaid, &i.Terms.BToA.AllowPostpaid, &i.Terms.BToA.MinPostpaidPurchase, &i.Terms.BToA.MaxOutstandingPostpaid,
		&i.Status, &i.AcceptedByA, &i.AcceptedByB, &i.AcceptedAAt, &i.AcceptedBAt,
		&i.TerminationProposedByA, &i.TerminationProposedByB, &i.LastReactivatedAt,
		&i.TerminatedAt, &i.CompletedAt, &i.CreatedAt, &i.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func scanAmendment(row pgx.Row) (*models.LocalizationAmendment, error) {
	var a models.LocalizationAmendment
	err := row.Scan(
		&a.ID, &a.IntegrationID, &a.ProposedByDomainID,
		&a.Terms.AToB.AllowPrepaid, &a.Terms.AToB.AllowPostpaid, &a.Terms.AToB.MinPostpaidPurchase, &a.Terms.AToB.MaxOutstandingPostpaid,
		&a.Terms.BToA.AllowPrepaid, &a.Terms.BToA.AllowPostpaid, &a.Terms.BToA.MinPostpaidPurchase, &a.Terms.BToA.MaxOutstandingPostpaid,
		&a.AcceptedByA, &a.AcceptedByB, &a.Status, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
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
