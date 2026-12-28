package http

import (
	"context"

	"greenlight/modules/users/app"
	"greenlight/shared/mux"
)

type Handler struct {
	service *app.Service
}

func NewHandler(service *app.Service) *Handler {
	if service == nil {
		panic("service cannot be nil")
	}

	return &Handler{
		service: service,
	}
}

func Register(ctx context.Context, mux *mux.Mux, h *Handler) error {
	mux.HandleRoute("POST /v1/users", h.RegisterUserHandler)
	mux.HandleRoute("PUT /v1/users/password", h.UpdateUserPasswordHandler)
	mux.HandleRoute("PUT /v1/users/activate", h.ActivateUserHandler)

	return nil
}
