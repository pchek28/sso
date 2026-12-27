package core_security

import (
	"crypto/ed25519"
	"encoding/base64"
)

type JWK struct {
	Kid string
	Kty string
	Alg string
	Use string
	Crv string
	X   string
}

func (i *JWTIssuer) JWKS() []JWK {
	pub := i.Key.Public().(ed25519.PublicKey)

	return []JWK{{
		Kid: i.Kid,
		Kty: "OKP",
		Alg: "EdDSA",
		Use: "sig",
		Crv: "Ed25519",
		X:   base64.RawURLEncoding.EncodeToString(pub),
	}}
}
