package contract

import (
	"context"
	"greenlight/shared/types"
)

type UsersContract interface {
	PingUsers(PingUsersRequest) error
	GetUserByEmail(ctx context.Context, email string) (types.User, error)
	GetUserByID(ctx context.Context, userID types.UserID) (types.User, error)
	GetPermissionsByUserID(ctx context.Context, userID types.UserID) ([]types.Permission, error)
}

type PingUsersRequest struct{}
