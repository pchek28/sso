package auth_transport_grpc

import (
	"context"
	"errors"

	ssov1 "github.com/pchek28/protos/gen/go/sso"
	core_domain "github.com/pchek28/sso/internal/core/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) Refresh(ctx context.Context, req *ssov1.RefreshRequest) (*ssov1.TokenPair, error) {
	if req.GetRefreshToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh_token is required")
	}

	tokens, err := h.svc.Refresh(ctx, req.GetRefreshToken())
	if err != nil {
		if errors.Is(err, core_domain.ErrTokenReused) {
			h.log.Warn("refresh token reuse detected")
		}
		if errors.Is(err, core_domain.ErrTokenReused) || errors.Is(err, core_domain.ErrInvalidToken) {
			return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
		}
		return nil, h.toStatus(err)
	}

	return &ssov1.TokenPair{
		AccessToken:  tokens.Access,
		RefreshToken: tokens.Refresh,
		ExpiresIn:    tokens.ExpiresIn,
	}, nil
}
