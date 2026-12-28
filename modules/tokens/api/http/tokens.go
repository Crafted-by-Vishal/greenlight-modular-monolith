package http

import (
	"context"
	"greenlight/modules/tokens/app"
	"greenlight/shared/json"
	"net/http"
)

func (h *Handler) CreatePasswordResetTokenHandler(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {

	var input CreateActivationTokenRequest
	err := json.ReadJSON(w, r, &input)
	if err != nil {
		return r, err
	}

	err = h.service.CreatePasswordResetTokenHandler(ctx, app.PasswordResetTokenRequest{
		Email: input.Email,
	})
	if err != nil {
		return r, err
	}

	err = json.WriteJSON(w, http.StatusOK, CreateActivation200TokenResponse{Message: "an email will be sent to you containing instructions"}, nil)

	return r, err
}

func (h Handler) CreateActivationTokenHandler(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {

	var input CreateActivationTokenRequest
	err := json.ReadJSON(w, r, &input)
	if err != nil {
		return r, err
	}

	err = h.service.CreateActivationToken(ctx, app.ActivationTokenRequest{
		Email: input.Email,
	})
	if err != nil {
		return r, err
	}

	err = json.WriteJSON(w, http.StatusOK, CreateActivation200TokenResponse{Message: "an email will be sent to you containing instructions"}, nil)

	return r, nil
}

func (h Handler) CreateAuthenticationJWTHandler(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {

	var input CreateAuthenticationTokenRequest
	err := json.ReadJSON(w, r, &input)
	if err != nil {
		return r, err
	}

	token, err := h.service.CreateAuthenticationToken(ctx, app.AuthenticationTokenRequest{
		Email:    input.Email,
		Password: input.Password,
	})
	if err != nil {
		return r, err
	}

	err = json.WriteJSON(w, http.StatusOK, CreateAuthenticationToken200Response{
		Token: token,
	}, nil)
	if err != nil {
		return r, err
	}

	return r, nil
}
