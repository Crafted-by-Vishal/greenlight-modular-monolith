package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"greenlight/shared/ctxt"
	"greenlight/shared/types"
	"greenlight/shared/validators"
	"strconv"
	"time"

	"github.com/pascaldekloe/jwt"
)

func (s *Service) CreateScopedToken(
	ctx context.Context,
	userID types.UserID,
	ttl time.Duration,
	scope types.TokenScope,
) (types.Token, error) {
	token := types.Token{
		Plaintext: rand.Text(),
		UserID:    int64(userID),
		Expiry:    time.Now().Add(ttl),
		Scope:     string(scope),
	}

	hash := sha256.Sum256([]byte(token.Plaintext))
	token.Hash = hash[:]

	return token, nil
}

func (s *Service) ValidateToken(ctx context.Context, token string) error {
	v := validators.New()
	v.Check(token != "", "token", "must be provided")
	v.Check(len(token) == 26, "token", "must be 26 bytes long")
	return v.ValidatorError()
}

func (s *Service) TokenHashFromToken(ctx context.Context, token string) ([]byte, error) {
	tokenHash := sha256.Sum256([]byte(token))
	return tokenHash[:], nil
}

type PasswordResetTokenRequest struct {
	Email string
	validators.Validator
}

func (r *PasswordResetTokenRequest) Validate() error {
	r.ValidateEmail(r.Email)
	return r.ValidatorError()
}

func (s *Service) CreatePasswordResetTokenHandler(ctx context.Context, request PasswordResetTokenRequest) error {
	logger := ctxt.LoggerFromContext(ctx)
	err := request.Validate()
	if err != nil {
		return err
	}

	user, err := s.modulesContracts.GetUserByEmail(ctx, request.Email)
	if err != nil {
		if errors.Is(err, types.ErrRecordNoFound) {
			request.AddError("email", "no matching email address found")
			return request.ValidatorError()
		}
		logger.Error("failed to get user by email", "err", err)
		return err
	}

	token, err := s.CreateScopedToken(ctx, user.UserID, time.Hour, types.TokenScopePasswordReset)
	if err != nil {
		logger.Error("failed to create scoped token", "err", err)
		return err
	}

	err = s.tokensRepo.SetToken(ctx, token)
	if err != nil {
		logger.Error("failed to set token", "err", err)
		return err
	}

	s.background.Go(func() {
		err := s.modulesContracts.SendUserActivationEmail(context.Background(), request.Email, token.Plaintext, int64(user.UserID))
		if err != nil {
			logger.Error("failed to send user activation email", "err", err)
			return
		}
	})

	return nil
}

type ActivationTokenRequest struct {
	Email string
	validators.Validator
}

func (r *ActivationTokenRequest) Validate() error {
	r.ValidateEmail(r.Email)
	return r.ValidatorError()
}

func (s *Service) CreateActivationToken(ctx context.Context, request ActivationTokenRequest) error {
	logger := ctxt.LoggerFromContext(ctx)
	err := request.Validate()
	if err != nil {
		return err
	}

	user, err := s.modulesContracts.GetUserByEmail(ctx, request.Email)
	if err != nil {
		if errors.Is(err, types.ErrRecordNoFound) {
			request.AddError("email", "no matching email address found")
			return request.ValidatorError()
		}
		logger.Error("failed to get user by email", "err", err)
		return err
	}

	if user.Activated {
		request.AddError("email", "user has already been activated")
		return request.ValidatorError()
	}

	token, err := s.CreateScopedToken(ctx, user.UserID, 3*24*time.Hour, types.TokenScopeActivation)
	if err != nil {
		logger.Error("failed to create scoped token", "err", err)
		return err
	}

	err = s.tokensRepo.SetToken(ctx, token)
	if err != nil {
		logger.Error("failed to set token", "err", err)
		return err
	}

	s.background.Go(func() {
		err := s.modulesContracts.SendUserActivationEmail(context.Background(), request.Email, token.Plaintext, int64(user.UserID))
		if err != nil {
			logger.Error("failed to send user activation email", "err", err)
			return
		}
	})

	return nil
}

type AuthenticationTokenRequest struct {
	Email    string
	Password string
	validators.Validator
}

func (r AuthenticationTokenRequest) Validate() error {
	r.Check(r.Email != "", "email", "email is required")
	r.Check(r.Password != "", "password", "password is required")

	return r.ValidatorError()
}

func (s *Service) CreateAuthenticationToken(ctx context.Context, request AuthenticationTokenRequest) (string, error) {
	logger := ctxt.LoggerFromContext(ctx)

	if err := request.Validate(); err != nil {
		return "", err
	}

	user, err := s.modulesContracts.GetUserByEmail(ctx, request.Email)
	if err != nil {
		if errors.Is(err, types.ErrRecordNoFound) {
			return "", types.NewInvalidInputError("invalid_credentials", "invalid authentication credentials")
		}
		return "", err
	}

	matches, err := user.Password.Matches(request.Password)
	if err != nil {
		return "", err
	}

	if !matches {
		return "", types.NewInvalidInputError("invalid_credentials", "invalid authentication credentials")
	}

	token, err := s.CreateJWTAuthToken(ctx, user.UserID, 24*time.Hour)
	if err != nil {
		logger.Error("failed to create scoped token", "err", err)
		return "", err
	}

	return token, nil
}

const issuer = "greenlight.craftedbyvishal.dev"

func (s *Service) CreateJWTAuthToken(ctx context.Context, userID types.UserID, ttl time.Duration) (string, error) {
	var claims jwt.Claims
	claims.Subject = strconv.FormatInt(int64(userID), 10)
	claims.Issued = jwt.NewNumericTime(time.Now())
	claims.NotBefore = jwt.NewNumericTime(time.Now())
	claims.Expires = jwt.NewNumericTime(time.Now().Add(ttl))
	claims.Issuer = issuer
	claims.Audiences = []string{issuer}

	jwtBytes, err := claims.HMACSign(jwt.HS256, []byte(s.config.Jwt.Secret))

	return string(jwtBytes), err
}

func (s *Service) VerifyJWT(ctx context.Context, token string) (types.UserID, error) {
	logger := ctxt.LoggerFromContext(ctx)
	claims, err := jwt.HMACCheck([]byte(token), []byte(s.config.Jwt.Secret))
	if err != nil {
		logger.Error("jwt HMACCheck failed", "err", err)
		return 0, types.ErrInvalidJWT
	}
	if claims.Issuer != issuer {
		logger.Error("issuer mismatch")
		return 0, types.ErrInvalidJWT
	}

	if !claims.Valid(time.Now()) {
		logger.Error("token expired")
		return 0, types.ErrInvalidJWT
	}

	if !claims.AcceptAudience(issuer) {
		logger.Error("audience not allowed")
		return 0, types.ErrInvalidJWT
	}

	userId, err := strconv.Atoi(claims.Subject)
	if err != nil {
		logger.Error(err.Error())
		return 0, err
	}

	return types.UserID(userId), nil
}
