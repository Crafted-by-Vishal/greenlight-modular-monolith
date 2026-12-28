package app

import (
	"context"
	"greenlight/shared/types"
)

type ModulesContracts interface {
	GetUserByEmail(ctx context.Context, email string) (types.User, error)
	SendUserActivationEmail(ctx context.Context, email string, plainTextToken string, userID int64) error
	SendPasswordResetEmail(ctx context.Context, email string, plainTextToken string) error
}
