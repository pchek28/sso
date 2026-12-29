package auth_service

import core_security "github.com/pchek28/sso/internal/core/security"

func (s *Service) JWKS() []core_security.JWK {
	return s.jwt.JWKS()
}
