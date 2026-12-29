package db

import (
	"context"
	"database/sql"
	"errors"
	"greenlight/modules/users/adapters/db/dbmodels"
	"greenlight/modules/users/app"
	"greenlight/shared/transaction"
	"greenlight/shared/types"

	"github.com/lib/pq"
)

type RegisterUserRepository struct {
	db *sql.DB
}

func NewRegisterUserRepository(db *sql.DB) *RegisterUserRepository {
	if db == nil {
		panic("db cannot be nil")
	}
	return &RegisterUserRepository{db: db}
}

func (r RegisterUserRepository) RegisterUser(
	ctx context.Context,
	ru types.User,
	scope types.TokenScope,
	codes []types.Permission,
	updateFn func(
		ctx context.Context,
		userID types.UserID,
		scope types.TokenScope,
	) (types.Token, error),
) (_ types.User, token types.Token, err error) {

	err = transaction.UpdateInTx(ctx, r.db, func(ctx context.Context, tx *sql.Tx) error {
		queries := dbmodels.NewQueries(tx)
		result, err := queries.InsertUser(ctx, dbmodels.InsertUserParams{
			Name:         ru.Name,
			Email:        ru.Email,
			PasswordHash: string(ru.Password.Hash),
			Activated:    ru.Activated,
		})
		if err != nil {
			if pqErr, ok := errors.AsType[*pq.Error](err); ok && pqErr.Code == "23505" && pqErr.Constraint == "users_email_key" {
				return app.ErrDuplicateEmail
			}
			return err
		}

		permissions := make([]string, 0, len(codes))
		for _, v := range codes {
			permissions = append(permissions, string(v))
		}

		err = queries.GrantUserPermissions(ctx, dbmodels.GrantUserPermissionsParams{
			UserID:      result.UserID,
			Permissions: permissions,
		})
		if err != nil {
			return err
		}

		token, err = updateFn(ctx, types.UserID(result.UserID), scope)
		if err != nil {
			return err
		}
		ru.CreatedAt = result.CreatedAt
		ru.UserID = types.UserID(result.UserID)
		ru.Version = result.Version

		err = queries.InsertToken(ctx, dbmodels.CreateTokenParams{
			Hash:   token.Hash,
			UserID: token.UserID,
			Expiry: token.Expiry,
			Scope:  token.Scope,
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return types.User{}, types.Token{}, err
	}

	return ru, token, nil
}
