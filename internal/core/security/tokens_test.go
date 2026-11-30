package core_security

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestAccessTokenVerifiesWithJWKS(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	issuer := NewJWTIssuer(priv, "sso", 15*time.Minute)
	userID := uuid.New()

	raw, err := issuer.NewAccessToken(userID, true)
	if err != nil {
		t.Fatal(err)
	}

	jwk := issuer.JWKS()[0]
	x, err := base64.RawStdEncoding.DecodeString(jwk.X)
	if err != nil {
		t.Fatal(err)
	}

	var claims AccessClaims
	tok, err := jwt.ParseWithClaims(raw, &claims, func(tk *jwt.Token) (any, error) {
		if tk.Header["kid"] != jwk.Kid {
			t.Errorf("kid mismatch: token=%v jwks=%v", tk.Header["kid"], jwk.Kid)
		}
		return ed25519.PublicKey(x), nil
	}, jwt.WithValidMethods([]string{"EdDSA"}), jwt.WithIssuer("sso"))
	if err != nil {
		t.Fatalf("token did not verify: %v", err)
	}
	if !tok.Valid {
		t.Fatal("token is not valid")
	}
	if claims.Subject != userID.String() {
		t.Errorf("sub = %q, want %q", claims.Subject, userID)
	}
	if !claims.IsAdmin {
		t.Error("is_admin claim lost")
	}
}

func TestAccessTokenRejectedByForeignKey(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	foreignPub, _, _ := ed25519.GenerateKey(rand.Reader)

	issuer := NewJWTIssuer(priv, "sso", time.Minute)
	raw, err := issuer.NewAccessToken(uuid.New(), false)
	if err != nil {
		t.Fatal(err)
	}

	_, err = jwt.Parse(raw, func(*jwt.Token) (any, error) { return foreignPub, nil },
		jwt.WithValidMethods([]string{"EdDSA"}))
	if err == nil {
		t.Fatal("token signed by another key must not verify")
	}
}
