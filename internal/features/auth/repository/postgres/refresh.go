package auth_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	core_domain "github.com/pchek28/sso/internal/core/domain"
	core_postgres_pool "github.com/pchek28/sso/internal/core/repository/postgres"
)

func (r *Repository) RefreshTokenByHash(ctx context.Context, hash []byte) (core_domain.StoredRefreshToken, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeOut())
	defer cancel()

	var t core_domain.StoredRefreshToken

	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, family_id, user_agent, expires_at, revoked_at
		 FROM refresh_tokens WHERE token_hash = $1`,
		hash,
	).Scan(&t.ID, &t.UserID, &t.FamilyID, &t.UserAgent, &t.ExpiresAt, &t.RevokedAt)
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return t, core_domain.ErrInvalidToken
		}
		return t, fmt.Errorf("select refresh token: %w", err)
	}

	return t, nil
}

// RevokeRefreshToken отзывает токен, только если он ещё не отозван.
// false означает, что токен уже кто-то использовал.
func (r *Repository) RevokeRefreshToken(ctx context.Context, id uuid.UUID) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeOut())
	defer cancel()

	tag, err := r.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL`,
		id,
	)
	if err != nil {
		return false, fmt.Errorf("revoke refresh token: %w", err)
	}

	return tag.RowsAffected() == 1, nil
}

func (r *Repository) RevokeRefreshFamily(ctx context.Context, familyID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeOut())
	defer cancel()

	_, err := r.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = now() WHERE family_id = $1 AND revoked_at IS NULL`,
		familyID,
	)
	if err != nil {
		return fmt.Errorf("revoke token family: %w", err)
	}

	return nil
}

func (r *Repository) UserByID(ctx context.Context, id uuid.UUID) (core_domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeOut())
	defer cancel()

	var u core_domain.User

	err := r.pool.QueryRow(ctx,
		`SELECT id, email, pass_hash, is_admin, is_active FROM users WHERE id = $1`,
		id,
	).Scan(&u.ID, &u.Email, &u.PassHash, &u.IsAdmin, &u.IsActive)
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return u, core_domain.ErrUserNotFound
		}
		return u, fmt.Errorf("select user by id: %w", err)
	}

	return u, nil
}
