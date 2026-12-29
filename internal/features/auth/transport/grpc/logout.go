package auth_transport_grpc

import (
	"context"

	ssov1 "github.com/pchek28/protos/gen/go/sso"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) Logout(ctx context.Context, req *ssov1.LogoutRequest) (*ssov1.LogoutResponse, error) {
	if req.GetRefreshToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh_token is required")
	}

	if err := h.svc.Logout(ctx, req.GetRefreshToken()); err != nil {
		return nil, h.toStatus(err)
	}

	return &ssov1.LogoutResponse{}, nil
}
