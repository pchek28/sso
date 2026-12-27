package core_domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID       uuid.UUID
	Email    string
	PassHash string
	IsAdmin  bool
	IsActive bool
}

type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	FamilyID  uuid.UUID
	TokenHash []byte
	UserAgent string
	ExpiresAt time.Time
}

type Tokens struct {
	Access    string
	Refresh   string
	ExpiresIn int64 // lifetime
}

type StoredRefreshToken struct {
	RefreshToken
	RevokedAt *time.Time
}

var (
	ErrUserExists         = errors.New("user already exists")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid refresh token")
	ErrTokenReused        = errors.New("refresh token reused")
)
