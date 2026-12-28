package http

import (
	"greenlight/shared/types"
)

type CreateMovieRequest struct {
	Title   string        `json:"title"`
	Year    int           `json:"year"`
	Runtime types.Runtime `json:"runtime"`
	Genres  []string      `json:"genres"`
}

type CreateMovie201Response struct {
	MovieID int `json:"id"`
}

type RegisterUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterUser201Response struct {
	UserID    int  `json:"user_id"`
	Activated bool `json:"activated"`
}

type ActivateUserRequest struct {
	Token string `json:"token"`
}

type ActivateUser200Response struct {
	UserID    int  `json:"user_id"`
	Activated bool `json:"activated"`
}

type UpdateUserPasswordRequest struct {
	Password       string `json:"password"`
	TokenPlainText string `json:"token"`
}
