package dbmodels

import (
	"context"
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
