package authmw

import (
	"context"
	"greenlight/shared/types"
)

type ModulesContracts interface {
	VerifyJWT(ctx context.Context, token string) (types.UserID, error)
	GetUserByID(ctx context.Context, userID types.UserID) (types.User, error)
	GetPermissionsByUserID(ctx context.Context, userID types.UserID) ([]types.Permission, error)
}

type AuthMW struct {
	modulesContracts ModulesContracts
}

func NewAuthMW(contracts ModulesContracts) *AuthMW {
	if contracts == nil {
		panic("contracts cannot be nil")
	}

	return &AuthMW{modulesContracts: contracts}
}
