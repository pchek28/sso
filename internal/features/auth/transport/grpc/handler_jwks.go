package auth_transport_grpc

import (
	"context"

	ssov1 "github.com/pchek28/protos/gen/go/sso"
)

func (h *Handler) GetJWKS(_ context.Context, _ *ssov1.GetJWKSRequest) (*ssov1.GetJWKSResponse, error) {
	keys := h.svc.JWKS()

	out := make([]*ssov1.Key, 0, len(keys))
	for _, k := range keys {
		out = append(out, &ssov1.Key{
			Kid: k.Kid,
			Kty: k.Kty,
			Alg: k.Alg,
			Use: k.Use,
			Crv: k.Crv,
			X:   k.X,
		})
	}

	return &ssov1.GetJWKSResponse{Keys: out}, nil
}
