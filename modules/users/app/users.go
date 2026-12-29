package app

import (
	"context"
	"errors"
	"greenlight/modules/tokens/api/contract"
	"greenlight/shared/ctxt"
	"greenlight/shared/types"
	"greenlight/shared/validators"
	"time"
)

type UsersRepository interface {
	InsertUser(ctx context.Context, user types.User) (types.User, error)
	ActivateUser(ctx context.Context, token []byte, scope types.TokenScope) (types.User, error)
	UserByEmail(ctx context.Context, email string) (types.User, error)
	UserByID(ctx context.Context, userID types.UserID) (types.User, error)
	UpdateUserPassword(ctx context.Context, token []byte, passwordHash []byte) (types.User, error)
	GetPermissionsByUserID(ctx context.Context, userID types.UserID) ([]types.Permission, error)
}

var (
	ErrDuplicateEmail = errors.New("duplicate email")
)

type RegisterUser struct {
	Name     string
	Email    string
	Password string
	validators.Validator
}

func (v *RegisterUser) Validate() error {
	v.Check(v.Name != "", "name", "must be provided")
	v.Check(len(v.Name) <= 500, "name", "must not be more than 500 bytes long")

	v.ValidateEmail(v.Email)

	ValidatePlaintextPassword(v.Validator, v.Password)

	return v.ValidatorError()
}

func ValidatePlaintextPassword(v validators.Validator, password string) {
	v.Check(password != "", "password", "must be provided")
	v.Check(len(password) >= 8, "password", "must be at least 8 bytes long")
	v.Check(len(password) <= 72, "password", "must not be more than 72 bytes long")
}

type RegisterUserRepository interface {
	RegisterUser(
		ctx context.Context,
		ru types.User,
		scope types.TokenScope,
		codes []types.Permission,
		updateFn func(
			ctx context.Context,
			userID types.UserID,
			scope types.TokenScope,
		) (types.Token, error),
	) (types.User, types.Token, error)
}

func (s *Service) RegisterUser(ctx context.Context, user RegisterUser) (types.User, error) {
	logger := ctxt.LoggerFromContext(ctx)
	if err := user.Validate(); err != nil {
		return types.User{}, err
	}

	ru := types.User{
		Name:      user.Name,
		Email:     user.Email,
		Activated: false,
	}

	if err := ru.Password.Set(user.Password); err != nil {
		return types.User{}, err
	}

	ru, token, err := s.registerUserRepo.RegisterUser(
		ctx,
		ru,
		types.TokenScopeActivation,
		[]types.Permission{types.MoviesRead},
		func(
			ctx context.Context,
			userID types.UserID,
			scope types.TokenScope,
		) (types.Token, error) {
			token, err := s.modulesContracts.CreateScopedToken(ctx, contract.CreateScopedTokenRequest{
				UserID: userID,
				Ttl:    3 * 24 * time.Hour,
				Scope:  scope,
			})
			if err != nil {
				logger.Error("failed to create activation token", "err", err)
				return types.Token{}, err
			}
			return token, nil
		},
	)
	if err != nil {
		if errors.Is(err, ErrDuplicateEmail) {
			user.AddError("email", "a user with this email address already exists")
			return types.User{}, user.ValidatorError()
		}

		logger.Error("failed to register user", "err", err)
		return types.User{}, err
	}

	s.background.Go(func() {
		err := s.modulesContracts.SendUserWelcomeEmail(
			context.Background(),
			user.Email,
			token.Plaintext,
			int64(ru.UserID),
		)
		if err != nil {
			logger.Error("failed to send user welcome email", "err", err)
		}
	})

	return ru, nil
}

func (s *Service) ActivateUserByToken(ctx context.Context, token string) (types.User, error) {
	logger := ctxt.LoggerFromContext(ctx)

	err := s.modulesContracts.ValidateToken(ctx, token)
	if err != nil {
		logger.Error("invalid token", "err", err)
		return types.User{}, err
	}

	tokenHash, err := s.modulesContracts.TokenHashFromToken(ctx, token)
	if err != nil {
		logger.Error("failed to get token hash from token", "err", err)
		return types.User{}, err
	}

	user, err := s.usersRepo.ActivateUser(ctx, tokenHash, types.TokenScopeActivation)
	if err != nil {
		if errors.Is(err, types.ErrRecordNoFound) {
			return types.User{}, types.NewNotFoundError("not_found", "Token not found")
		}
		return types.User{}, err
	}

	return types.User{
		UserID:    user.UserID,
		Activated: user.Activated,
		Version:   user.Version,
	}, nil
}

func (s *Service) UpdateUserPasswordByToken(ctx context.Context, token string, password string) (types.User, error) {
	logger := ctxt.LoggerFromContext(ctx)

	err := s.modulesContracts.ValidateToken(ctx, token)
	if err != nil {
		logger.Error("invalid token", "err", err)
		return types.User{}, err
	}

	tokenHash, err := s.modulesContracts.TokenHashFromToken(ctx, token)
	if err != nil {
		logger.Error("failed to get token hash from token", "err", err)
		return types.User{}, err
	}

	pass := types.Password{}
	err = pass.Set(password)
	if err != nil {
		logger.Error("failed to create password hash", "err", err)
		return types.User{}, err
	}
	user, err := s.usersRepo.UpdateUserPassword(ctx, tokenHash, pass.Hash)
	if err != nil {
		if errors.Is(err, types.ErrRecordNoFound) {
			return types.User{}, types.NewNotFoundError("not_found", "Token not found")
		}
		return types.User{}, err
	}

	return types.User{
		UserID:  user.UserID,
		Version: user.Version,
	}, nil
}

func (s *Service) GetUserByEmail(ctx context.Context, email string) (types.User, error) {
	return s.usersRepo.UserByEmail(ctx, email)
}

func (s *Service) GetUserByID(ctx context.Context, userID types.UserID) (types.User, error) {
	return s.usersRepo.UserByID(ctx, userID)
}

func (s *Service) GetPermissionsByUserID(ctx context.Context, userID types.UserID) ([]types.Permission, error) {
	return s.usersRepo.GetPermissionsByUserID(ctx, userID)
}
