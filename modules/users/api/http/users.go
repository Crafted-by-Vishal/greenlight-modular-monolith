package http

import (
	"context"
	"greenlight/modules/users/app"
	"greenlight/shared/json"
	"net/http"
)

func (h Handler) RegisterUserHandler(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {
	var input RegisterUserRequest
	err := json.ReadJSON(w, r, &input)
	if err != nil {
		return r, err
	}
	user, err := h.service.RegisterUser(ctx, app.RegisterUser{
		Name:     input.Name,
		Email:    input.Email,
		Password: input.Password,
	})
	if err != nil {
		return r, err
	}

	err = json.WriteJSON(w, http.StatusCreated, RegisterUser201Response{UserID: int(user.UserID), Activated: user.Activated}, nil)

	if err != nil {
		return r, err
	}

	return r, nil
}

func (h Handler) UpdateUserPasswordHandler(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {

	var input UpdateUserPasswordRequest
	err := json.ReadJSON(w, r, &input)
	if err != nil {
		return r, err
	}

	user, err := h.service.UpdateUserPasswordByToken(ctx, input.TokenPlainText, input.Password)
	if err != nil {
		return r, err
	}

	err = json.WriteJSON(w, http.StatusOK, ActivateUser200Response{UserID: int(user.UserID), Activated: user.Activated}, nil)

	return r, err
}

func (h Handler) ActivateUserHandler(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {
	var input ActivateUserRequest
	err := json.ReadJSON(w, r, &input)
	if err != nil {
		return r, err
	}

	user, err := h.service.ActivateUserByToken(ctx, input.Token)
	if err != nil {
		return r, err
	}

	err = json.WriteJSON(w, http.StatusOK, ActivateUser200Response{UserID: int(user.UserID), Activated: user.Activated}, nil)

	return r, err
}
