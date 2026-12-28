package db

import (
	"context"
	"database/sql"
	"errors"
	"greenlight/modules/users/adapters/db/dbmodels"
	"greenlight/modules/users/app"
	"greenlight/shared/transaction"
	"greenlight/shared/types"
	"time"

	"github.com/lib/pq"
)

type UsersRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UsersRepository {
	return &UsersRepository{db: db}
}

func (ur *UsersRepository) InsertUser(ctx context.Context, user types.User) (types.User, error) {
	queries := dbmodels.NewQueries(ur.db)
	result, err := queries.InsertUser(ctx, dbmodels.InsertUserParams{
		Name:         user.Name,
		Email:        user.Email,
		PasswordHash: string(user.Password.Hash),
	})
	if err != nil {
		if pqErr, ok := errors.AsType[*pq.Error](err); ok && pqErr.Code == "23505" && pqErr.Constraint == "users_email_key" {
			return types.User{}, app.ErrDuplicateEmail
		}

		return types.User{}, nil
	}

	return types.User{
		UserID:    types.UserID(result.UserID),
		CreatedAt: result.CreatedAt,
		Name:      user.Name,
		Email:     user.Email,
		Password:  user.Password,
		Activated: user.Activated,
		Version:   user.Version,
	}, nil
}

func (ur *UsersRepository) ActivateUser(ctx context.Context, token []byte, scope types.TokenScope) (types.User, error) {
	var u types.User

	err := transaction.UpdateInTx(ctx, ur.db, func(ctx context.Context, tx *sql.Tx) error {
		queries := dbmodels.NewQueries(tx)
		result, err := queries.UserByToken(ctx, dbmodels.UserByTokenParams{
			TokenHash: token,
			Scope:     string(scope),
			Expiry:    time.Now(),
		})
		if err != nil {
			return err
		}

		result.Activated = true
		aresult, err := queries.ActivateUser(ctx, dbmodels.ActivateUserRequest(result))
		if err != nil {
			return err
		}

		err = queries.DeleteAllTokensForUser(ctx, dbmodels.DeleteAllTokensForUserRequest{
			UserID: aresult.UserID,
			Scope:  string(scope),
		})
		if err != nil {
			return err
		}

		u.UserID = types.UserID(aresult.UserID)
		u.Activated = aresult.Activated
		u.Version = aresult.Version

		return nil
	})
	if err != nil {
		return types.User{}, err
	}

	return types.User{
		UserID:    types.UserID(u.UserID),
		Activated: u.Activated,
		Version:   u.Version,
	}, nil
}

func (ur *UsersRepository) UpdateUserPassword(ctx context.Context, token []byte, passwordHash []byte) (types.User, error) {
	var u types.User

	err := transaction.UpdateInTx(ctx, ur.db, func(ctx context.Context, tx *sql.Tx) error {
		queries := dbmodels.NewQueries(tx)
		scope := types.TokenScopePasswordReset
		result, err := queries.UserByToken(ctx, dbmodels.UserByTokenParams{
			TokenHash: token,
			Scope:     string(scope),
			Expiry:    time.Now(),
		})
		if err != nil {
			return err
		}

		aresult, err := queries.UpdateUserPassword(ctx, dbmodels.UpdateUserPasswordRequest{
			UserID:   result.UserID,
			Version:  result.Version,
			Password: passwordHash,
		})
		if err != nil {
			return err
		}

		err = queries.DeleteAllTokensForUser(ctx, dbmodels.DeleteAllTokensForUserRequest{
			UserID: aresult.UserID,
			Scope:  string(scope),
		})
		if err != nil {
			return err
		}

		u.UserID = types.UserID(aresult.UserID)
		u.Version = aresult.Version

		return nil
	})
	if err != nil {
		return types.User{}, err
	}

	return types.User{
		UserID:  types.UserID(u.UserID),
		Version: u.Version,
	}, nil
}

func (ur *UsersRepository) UserByEmail(ctx context.Context, email string) (types.User, error) {
	queries := dbmodels.NewQueries(ur.db)
	result, err := queries.UserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return types.User{}, types.ErrRecordNoFound
		}

		return types.User{}, err
	}

	user := types.User{
		UserID:    types.UserID(result.UserID),
		CreatedAt: result.CreatedAt,
		Name:      result.Name,
		Email:     result.Email,
		Password: types.Password{
			Hash: result.PasswordHash,
		},
		Activated: result.Activated,
		Version:   result.Version,
	}

	return user, nil
}

func (ur *UsersRepository) UserByID(ctx context.Context, userID types.UserID) (types.User, error) {
	queries := dbmodels.NewQueries(ur.db)
	result, err := queries.UserByID(ctx, int64(userID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return types.User{}, types.ErrRecordNoFound
		}

		return types.User{}, err
	}

	user := types.User{
		UserID:    types.UserID(result.UserID),
		CreatedAt: result.CreatedAt,
		Name:      result.Name,
		Email:     result.Email,
		Password: types.Password{
			Hash: result.PasswordHash,
		},
		Activated: result.Activated,
		Version:   result.Version,
	}

	return user, nil
}

func (ur *UsersRepository) GetPermissionsByUserID(ctx context.Context, userID types.UserID) ([]types.Permission, error) {
	queries := dbmodels.NewQueries(ur.db)
	result, err := queries.PermissionsByUserID(ctx, int64(userID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, types.ErrRecordNoFound
		}

		return nil, err
	}

	permissions := []types.Permission{}
	for _, permission := range result.Permissions {
		permissions = append(permissions, types.Permission(permission))
	}

	return permissions, nil
}
