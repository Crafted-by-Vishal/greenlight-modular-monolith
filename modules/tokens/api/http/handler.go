package http

import (
	"context"
	"greenlight/modules/tokens/app"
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

	mux.HandleRoute("PUT /v1/tokens/password-reset", h.CreatePasswordResetTokenHandler)
	mux.HandleRoute("PUT /v1/tokens/activation", h.CreateActivationTokenHandler)
	mux.HandleRoute("POST /v1/tokens/authentication", h.CreateAuthenticationJWTHandler)

	return nil
}
