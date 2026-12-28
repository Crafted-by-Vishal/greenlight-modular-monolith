package db

import (
	"context"
	"database/sql"
	"greenlight/modules/tokens/adapters/db/dbmodels"
	"greenlight/shared/ctxt"
	"greenlight/shared/types"
)

type TokensRepository struct {
	db *sql.DB
}

func NewTokensRepository(db *sql.DB) *TokensRepository {
	if db == nil {
		panic("db cannot be nil")
	}

	return &TokensRepository{db: db}
}

func (tr *TokensRepository) SetToken(ctx context.Context, token types.Token) error {
	queries := dbmodels.NewQueries(tr.db)
	ctxt.LoggerFromContext(ctx).Info("set token", "token", token.UserID)
	return queries.InsertToken(ctx, dbmodels.CreateTokenParams{
		Hash:   token.Hash,
		UserID: token.UserID,
		Expiry: token.Expiry,
		Scope:  token.Scope,
	})
}
