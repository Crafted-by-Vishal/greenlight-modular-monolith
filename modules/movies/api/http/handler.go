package http

import (
	"context"
	"greenlight/modules/auth/api/authmw"
	"greenlight/modules/movies/app"
	"greenlight/shared/mux"
	"greenlight/shared/types"
)

type Handler struct {
	service *app.Service
	authMW  *authmw.AuthMW
}

func NewHandler(authMW *authmw.AuthMW, service *app.Service) *Handler {
	if authMW == nil {
		panic("authMW cannot be nil")
	}
	if service == nil {
		panic("service cannot be nil")
	}

	return &Handler{
		service: service,
		authMW:  authMW,
	}
}

func Register(ctx context.Context, mux *mux.Mux, h *Handler) error {
	mux.HandleRoute(
		"POST /v1/movies",
		h.CreateMovieHandler,
		h.authMW.RequireActivationMW,
		h.authMW.RequirePermission(types.MoviesWrite),
	)
	mux.HandleRoute(
		"GET /v1/movies/{id}",
		h.GetMovieHandler,
		h.authMW.RequireActivationMW,
		h.authMW.RequirePermission(types.MoviesRead),
	)

	return nil
}
