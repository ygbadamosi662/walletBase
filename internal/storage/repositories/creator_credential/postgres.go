package creator_credential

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

func (r *CreatorCredentialRepository) savePostgres(ctx context.Context, dto SaveCreatorCredentialDTO) (*models.CreatorCredential, error) {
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

	var cred models.CreatorCredential
	err := exec.QueryRow(ctx, `
		INSERT INTO creator_credentials (id, creator_id, name, key_prefix, key_hash, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, creator_id, name, key_prefix, key_hash, revoked_at, last_used_at, created_at
	`, id, dto.CreatorID, dto.Name, dto.KeyPrefix, dto.KeyHash, now).Scan(
		&cred.ID, &cred.CreatorID, &cred.Name, &cred.KeyPrefix, &cred.KeyHash,
		&cred.RevokedAt, &cred.LastUsedAt, &cred.CreatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("save creator credential", err)
	}
	return &cred, nil
}

func (r *CreatorCredentialRepository) findByIDPostgres(ctx context.Context, id string) (*models.CreatorCredential, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var cred models.CreatorCredential
	err := exec.QueryRow(ctx, `
		SELECT id, creator_id, name, key_prefix, key_hash, revoked_at, last_used_at, created_at
		FROM creator_credentials
		WHERE id = $1
	`, id).Scan(
		&cred.ID, &cred.CreatorID, &cred.Name, &cred.KeyPrefix, &cred.KeyHash,
		&cred.RevokedAt, &cred.LastUsedAt, &cred.CreatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find creator credential by id", err)
	}
	return &cred, nil
}

func (r *CreatorCredentialRepository) findByKeyPrefixPostgres(ctx context.Context, keyPrefix string) (*models.CreatorCredential, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	var cred models.CreatorCredential
	err := exec.QueryRow(ctx, `
		SELECT id, creator_id, name, key_prefix, key_hash, revoked_at, last_used_at, created_at
		FROM creator_credentials
		WHERE key_prefix = $1
	`, keyPrefix).Scan(
		&cred.ID, &cred.CreatorID, &cred.Name, &cred.KeyPrefix, &cred.KeyHash,
		&cred.RevokedAt, &cred.LastUsedAt, &cred.CreatedAt,
	)
	if err != nil {
		return nil, repositories.MapPGError("find creator credential by prefix", err)
	}
	return &cred, nil
}

func (r *CreatorCredentialRepository) listByCreatorPostgres(ctx context.Context, creatorID string) ([]models.CreatorCredential, error) {
	pool := r.driver.Postgres
	if pool == nil {
		return nil, fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	rows, err := exec.Query(ctx, `
		SELECT id, creator_id, name, key_prefix, key_hash, revoked_at, last_used_at, created_at
		FROM creator_credentials
		WHERE creator_id = $1
		ORDER BY created_at DESC
	`, creatorID)
	if err != nil {
		return nil, repositories.MapPGError("list creator credentials", err)
	}
	defer rows.Close()

	out := make([]models.CreatorCredential, 0)
	for rows.Next() {
		var cred models.CreatorCredential
		if err := rows.Scan(
			&cred.ID, &cred.CreatorID, &cred.Name, &cred.KeyPrefix, &cred.KeyHash,
			&cred.RevokedAt, &cred.LastUsedAt, &cred.CreatedAt,
		); err != nil {
			return nil, repositories.MapPGError("scan creator credential", err)
		}
		out = append(out, cred)
	}
	if err := rows.Err(); err != nil {
		return nil, repositories.MapPGError("iterate creator credentials", err)
	}
	return out, nil
}

func (r *CreatorCredentialRepository) findByFilterPostgres(ctx context.Context, filter CreatorCredentialFilter) (*repositories.PaginationDTO[*models.CreatorCredential], error) {
	list, err := r.listByCreatorPostgres(ctx, filter.CreatorID)
	if err != nil {
		return nil, err
	}
	items := make([]*models.CreatorCredential, 0, len(list))
	for i := range list {
		c := list[i]
		items = append(items, &c)
	}
	return &repositories.PaginationDTO[*models.CreatorCredential]{
		Items: items,
		Meta: repositories.PaginationMeta{
			Total:      int64(len(items)),
			TotalPages: 1,
			Page:       1,
			Size:       len(items),
		},
	}, nil
}

func (r *CreatorCredentialRepository) revokePostgres(ctx context.Context, creatorID, credentialID string, revokedAt time.Time) error {
	pool := r.driver.Postgres
	if pool == nil {
		return fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	query := `
		UPDATE creator_credentials
		SET revoked_at = $2
		WHERE id = $1 AND revoked_at IS NULL
	`
	args := []any{credentialID, revokedAt}
	if creatorID != "" {
		query += " AND creator_id = $3"
		args = append(args, creatorID)
	}

	tag, err := exec.Exec(ctx, query, args...)
	if err != nil {
		return repositories.MapPGError("revoke creator credential", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("revoke creator credential: %w", models.ErrNotFound)
	}
	return nil
}

func (r *CreatorCredentialRepository) touchLastUsedPostgres(ctx context.Context, credentialID string, usedAt time.Time) error {
	pool := r.driver.Postgres
	if pool == nil {
		return fmt.Errorf("postgres pool is not initialized")
	}
	exec := dbs.GetExecutor(ctx, pool)

	if _, err := exec.Exec(ctx, `
		UPDATE creator_credentials SET last_used_at = $2 WHERE id = $1
	`, credentialID, usedAt); err != nil {
		return repositories.MapPGError("touch creator credential", err)
	}
	return nil
}
