package contract

import (
	"context"
	"greenlight/shared/types"
	"time"
)

type TokensContract interface {
	ValidateToken(ctx context.Context, token string) error
	TokenHashFromToken(ctx context.Context, token string) ([]byte, error)
	VerifyJWT(ctx context.Context, token string) (types.UserID, error)
}

type CreateScopedTokenRequest struct {
	UserID types.UserID
	Ttl    time.Duration
	Scope  types.TokenScope
}
