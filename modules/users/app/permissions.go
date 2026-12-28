package app

import (
	"context"
	"greenlight/shared/types"
)

type PermissionsRepository interface {
	GrantUserPermissions(ctx context.Context, userID types.UserID, codes ...types.Permission) error
}
