package app

import (
	"context"
)

type ModulesContracts interface {
	SendUserWelcomeEmail(ctx context.Context, email string, plainTextToken string, userID int64) error
	ValidateToken(ctx context.Context, token string) error
	TokenHashFromToken(ctx context.Context, token string) ([]byte, error)
}
