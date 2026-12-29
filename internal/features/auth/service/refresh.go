package auth_service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	core_domain "github.com/pchek28/sso/internal/core/domain"
	core_security "github.com/pchek28/sso/internal/core/security"
)

// Refresh меняет refresh-токен на новую пару (rotation). Повторное
// использование старого токена считается кражей: отзывается вся цепочка.
func (s *Service) Refresh(ctx context.Context, raw string) (core_domain.Tokens, error) {
	var none core_domain.Tokens

	old, err := s.repo.RefreshTokenByHash(ctx, core_security.HashRefreshToken(raw))
	if err != nil {
		return none, err
	}
	if old.RevokedAt != nil {
		return none, s.reuse(ctx, old.FamilyID)
	}
	if time.Now().After(old.ExpiresAt) {
		return none, core_domain.ErrInvalidToken
	}

	// Пользователь читается заново: роль и блокировка могли измениться.
	user, err := s.repo.UserByID(ctx, old.UserID)
	if errors.Is(err, core_domain.ErrUserNotFound) || (err == nil && !user.IsActive) {
		return none, core_domain.ErrInvalidToken
	}
	if err != nil {
		return none, fmt.Errorf("find user: %w", err)
	}

	revoked, err := s.repo.RevokeRefreshToken(ctx, old.ID)
	if err != nil {
		return none, err
	}
	if !revoked {
		return none, s.reuse(ctx, old.FamilyID)
	}

	access, err := s.jwt.NewAccessToken(user.ID, user.IsAdmin)
	if err != nil {
		return none, fmt.Errorf("issue access token: %w", err)
	}

	newRaw, hash, err := core_security.NewRefreshToken()
	if err != nil {
		return none, fmt.Errorf("issue refresh token: %w", err)
	}

	err = s.repo.SaveRefreshToken(ctx, core_domain.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		FamilyID:  old.FamilyID, // та же цепочка
		TokenHash: hash,
		UserAgent: old.UserAgent,
		ExpiresAt: time.Now().Add(s.refreshTTL),
	})
	if err != nil {
		return none, fmt.Errorf("save refresh token: %w", err)
	}

	return core_domain.Tokens{
		Access:    access,
		Refresh:   newRaw,
		ExpiresIn: int64(s.jwt.TTL().Seconds()),
	}, nil
}

func (s *Service) reuse(ctx context.Context, familyID uuid.UUID) error {
	if err := s.repo.RevokeRefreshFamily(ctx, familyID); err != nil {
		return err
	}
	return core_domain.ErrTokenReused
}
