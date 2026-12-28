package dbmodels

import (
	"context"
	"time"
)

const insertUser = `--name: InsertUser
INSERT INTO users (name, email, password_hash, activated)
VALUES ($1, $2, $3, $4)
RETURNING id, created_at, version
`

type InsertUserParams struct {
	Name         string
	Email        string
	PasswordHash string
	Activated    bool
}

type InsertUserResult struct {
	UserID    int64
	CreatedAt time.Time
	Version   int
}

func (q *Queries) InsertUser(ctx context.Context, arg InsertUserParams) (InsertUserResult, error) {

	var result InsertUserResult
	err := q.db.QueryRowContext(ctx, insertUser,
		arg.Name,
		arg.Email,
		arg.PasswordHash,
		arg.Activated,
	).Scan(&result.UserID, &result.CreatedAt, &result.Version)
	if err != nil {
		return InsertUserResult{}, err
	}

	return result, nil
}

const userByEmail = `--name: UserByEmail
SELECT id, created_at, name, email, password_hash, activated, version
FROM users
WHERE email = $1
`

type UserByEmailResult struct {
	UserID       int64
	CreatedAt    time.Time
	Name         string
	Email        string
	PasswordHash []byte
	Activated    bool
	Version      int
}

func (q *Queries) UserByEmail(ctx context.Context, email string) (UserByEmailResult, error) {
	var result UserByEmailResult
	err := q.db.QueryRowContext(ctx, userByEmail, email).Scan(
		&result.UserID,
		&result.CreatedAt,
		&result.Name,
		&result.Email,
		&result.PasswordHash,
		&result.Activated,
		&result.Version,
	)
	if err != nil {
		return UserByEmailResult{}, err
	}

	return result, nil
}

const userByID = `--name: UserByID
SELECT id, created_at, name, email, password_hash, activated, version
FROM users
WHERE id = $1
`

type UserByIDResult struct {
	UserByEmailResult
}

func (q *Queries) UserByID(ctx context.Context, userID int64) (UserByIDResult, error) {
	var result UserByIDResult
	err := q.db.QueryRowContext(ctx, userByID, userID).Scan(
		&result.UserID,
		&result.CreatedAt,
		&result.Name,
		&result.Email,
		&result.PasswordHash,
		&result.Activated,
		&result.Version,
	)
	if err != nil {
		return UserByIDResult{}, err
	}

	return result, nil
}

const permissionsByUserID = `--name: PermissionsByUserID
SELECT p.code
FROM permissions p
INNER JOIN users_permissions up ON up.permission_id = p.id
INNER JOIN users u ON up.user_id = u.id
WHERE u.id = $1
`

type PermissionsByUserIDResult struct {
	Permissions []string
}

func (q *Queries) PermissionsByUserID(ctx context.Context, userID int64) (PermissionsByUserIDResult, error) {
	var result PermissionsByUserIDResult
	rows, err := q.db.QueryContext(ctx, permissionsByUserID, userID)
	if err != nil {
		return PermissionsByUserIDResult{}, err
	}

	for rows.Next() {
		var code string
		err := rows.Scan(&code)
		if err != nil {
			return PermissionsByUserIDResult{}, err
		}
		result.Permissions = append(result.Permissions, code)
	}

	if rows.Err() != nil {
		return PermissionsByUserIDResult{}, err
	}

	return result, nil
}

const activateUser = `--name: ActivateUser
UPDATE users
SET activated = $1, version = version + 1
WHERE id = $2 AND version = $3
RETURNING id, activated, version
`

type ActivateUserRequest struct {
	UserID    int64
	Version   int
	Activated bool
}

type ActivateUserResult struct {
	UserID    int64
	Version   int
	Activated bool
}

func (q *Queries) ActivateUser(ctx context.Context, arg ActivateUserRequest) (ActivateUserResult, error) {
	var result ActivateUserResult
	err := q.db.QueryRowContext(ctx, activateUser,
		arg.Activated,
		arg.UserID,
		arg.Version,
	).Scan(&result.UserID, &result.Activated, &result.Version)
	if err != nil {
		return ActivateUserResult{}, err
	}

	return result, nil
}

const updateUserPassword = `--name: UpdateUserPassword
UPDATE users
SET password = $1, version = version + 1
WHERE id = $2 AND version = $3
RETURNING id, activated, version
`

type UpdateUserPasswordRequest struct {
	UserID   int64
	Version  int
	Password []byte
}

type UpdateUserPasswordResult struct {
	UserID  int64
	Version int
}

func (q *Queries) UpdateUserPassword(ctx context.Context, arg UpdateUserPasswordRequest) (UpdateUserPasswordResult, error) {
	var result UpdateUserPasswordResult
	err := q.db.QueryRowContext(ctx, updateUserPassword,
		arg.Password,
		arg.UserID,
		arg.Version,
	).Scan(&result.UserID, &result.Version)
	if err != nil {
		return UpdateUserPasswordResult{}, err
	}

	return result, nil
}
