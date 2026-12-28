package db

import (
	"context"
	"database/sql"
	"greenlight/modules/users/adapters/db/dbmodels"
	"greenlight/shared/types"
)

type PermissionsRepository struct {
	db *sql.DB
}

func NewPermissionsiesRepository(db *sql.DB) *PermissionsRepository {
	return &PermissionsRepository{db: db}
}

func (r *PermissionsRepository) GrantUserPermissions(ctx context.Context, userID types.UserID, codes ...types.Permission) error {
	queries := dbmodels.NewQueries(r.db)

	permissions := make([]string, len(codes))
	for _, v := range codes {
		permissions = append(permissions, string(v))
	}

	return queries.GrantUserPermissions(ctx, dbmodels.GrantUserPermissionsParams{
		UserID:      int64(userID),
		Permissions: permissions,
	})
}
