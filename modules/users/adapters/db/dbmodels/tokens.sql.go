package dbmodels

import (
	"context"
	"database/sql"
	"errors"
	"greenlight/shared/types"
	"time"
)

const insertToken = `--name: InsertToken
INSERT INTO tokens (hash, user_id, expiry, scope)
VALUES ($1, $2, $3, $4)
`

type CreateTokenParams struct {
	Hash   []byte
	UserID int64
	Expiry time.Time
	Scope  string
}

func (q *Queries) InsertToken(ctx context.Context, arg CreateTokenParams) error {
	_, err := q.db.ExecContext(ctx, insertToken,
		arg.Hash,
		arg.UserID,
		arg.Expiry,
		arg.Scope,
	)
	return err
}

const userByToken = `--name: UserByToken
SELECT u.ID, u.activated, u.version
FROM users u
LEFT JOIN tokens t ON u.id = t.user_id
WHERE t.hash = $1 AND t.scope = $2 AND t.expiry > $3
`

type UserByTokenParams struct {
	TokenHash []byte
	Scope     string
	Expiry    time.Time
}
type UserByTokenResult struct {
	UserID    int64
	Version   int
	Activated bool
}

func (q *Queries) UserByToken(ctx context.Context, arg UserByTokenParams) (UserByTokenResult, error) {
	var result UserByTokenResult
	err := q.db.QueryRowContext(ctx, userByToken,
		arg.TokenHash,
		arg.Scope,
		arg.Expiry,
	).Scan(&result.UserID, &result.Activated, &result.Version)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return UserByTokenResult{}, types.ErrRecordNoFound
		}

		return UserByTokenResult{}, err
	}

	return result, nil
}

const deleteAllTokensForUser = `--name: DeleteAllTokensForUser
DELETE FROM tokens
WHERE scope = $1 AND user_id = $2
`

type DeleteAllTokensForUserRequest struct {
	UserID int64
	Scope  string
}

func (q *Queries) DeleteAllTokensForUser(ctx context.Context, arg DeleteAllTokensForUserRequest) error {
	_, err := q.db.ExecContext(ctx, deleteAllTokensForUser, arg.Scope, arg.UserID)
	return err
}
