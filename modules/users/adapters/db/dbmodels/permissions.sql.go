package dbmodels

import "context"

const grantUserPermissions = `--name: GrantUserPermissions
INSERT INTO users_permissions
SELECT $1, p.id FROM permissions p where p.code = ANY($2)
`

type GrantUserPermissionsParams struct {
	UserID      int64
	Permissions []string
}

func (q *Queries) GrantUserPermissions(ctx context.Context, arg GrantUserPermissionsParams) error {
	_, err := q.db.ExecContext(ctx, grantUserPermissions, arg.UserID, arg.Permissions)
	return err
}
