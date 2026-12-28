package app

import (
	"context"
	tokens "greenlight/modules/tokens/api/contract"
	"greenlight/shared/types"
)

type ModulesContracts interface {
	CreateScopedToken(ctx context.Context, request tokens.CreateScopedTokenRequest) (types.Token, error)
	SendUserWelcomeEmail(ctx context.Context, email string, plainTextToken string, userID int64) error
	ValidateToken(ctx context.Context, token string) error
	TokenHashFromToken(ctx context.Context, token string) ([]byte, error)
}
