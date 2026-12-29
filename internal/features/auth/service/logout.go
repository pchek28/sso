package auth_service

import (
	"context"
	"errors"

	core_domain "github.com/pchek28/sso/internal/core/domain"
	core_security "github.com/pchek28/sso/internal/core/security"
)

// Logout отзывает всю цепочку refresh-токенов этой сессии.
// Повторный вызов и неизвестный токен не считаются ошибкой.
func (s *Service) Logout(ctx context.Context, raw string) error {
	token, err := s.repo.RefreshTokenByHash(ctx, core_security.HashRefreshToken(raw))
	if errors.Is(err, core_domain.ErrInvalidToken) {
		return nil
	}
	if err != nil {
		return err
	}

	return s.repo.RevokeRefreshFamily(ctx, token.FamilyID)
}
