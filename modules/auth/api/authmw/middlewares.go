package authmw

import (
	"context"
	"errors"
	"greenlight/shared/ctxt"
	"greenlight/shared/mux"
	"greenlight/shared/types"
	"net/http"
	"slices"
	"strings"
)

func (h *AuthMW) AuthenticateMW(next mux.Handler) mux.Handler {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {
		w.Header().Add("Vary", "Authorization")

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			return next(ctx, w, r)
		}

		headerParts := strings.Split(authHeader, " ")
		if len(headerParts) != 2 || headerParts[0] != "Bearer" {
			return r, types.NewUnauthorizedError()
		}

		token := headerParts[1]
		userID, err := h.modulesContracts.VerifyJWT(ctx, token)
		if err != nil {
			if errors.Is(err, types.ErrInvalidJWT) {
				return r, types.NewUnauthorizedError()
			}
			return r, err
		}

		user, err := h.modulesContracts.GetUserByID(ctx, userID)
		if err != nil {
			if errors.Is(err, types.ErrRecordNoFound) {
				return r, types.NewUnauthorizedError()
			}

			return r, err
		}
		user.Password = types.Password{}

		ctx = ctxt.ContextWithUser(ctx, &user)
		r = r.WithContext(ctx)

		return next(ctx, w, r)
	}
}

func (h *AuthMW) RequireAuthenticationMW(next mux.Handler) mux.Handler {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {

		user := ctxt.UserFromContext(ctx)
		if user == nil {
			return r, types.NewUnauthorizedError()
		}

		return next(ctx, w, r)
	}
}

func (h *AuthMW) RequireActivationMW(next mux.Handler) mux.Handler {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {

		user := ctxt.UserFromContext(ctx)
		if user == nil {
			return r, types.NewUnauthorizedError()
		}

		if !user.Activated {
			return r, types.NewInvalidInputError(
				"inactive_user",
				"your user account must be activated to access this resource",
			)
		}

		return next(ctx, w, r)
	}
}

func (h *AuthMW) RequirePermission(permission types.Permission) mux.Middleware {
	return func(next mux.Handler) mux.Handler {
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {

			user := ctxt.UserFromContext(ctx)
			if user == nil {
				return r, types.NewUnauthorizedError()
			}

			permissions, err := h.modulesContracts.GetPermissionsByUserID(ctx, user.UserID)
			if err != nil {
				return r, err
			}

			if !slices.Contains(permissions, permission) {
				return r, types.NewForbiddenError("missing_permissions", "your user account doesn't have the necessary permissions to access this resource")
			}

			return next(ctx, w, r)
		}
	}
}
