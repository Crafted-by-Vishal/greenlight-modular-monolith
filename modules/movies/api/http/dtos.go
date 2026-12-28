package http

import "greenlight/shared/types"

type CreateMovieRequest struct {
	Title   string        `json:"title"`
	Year    int           `json:"year"`
	Runtime types.Runtime `json:"runtime"`
	Genres  []string      `json:"genres"`
}

type CreateMovie201Response struct {
	MovieID int `json:"id"`
}

type GetMovieByID200Response struct {
	Title   string        `json:"title"`
	Year    int           `json:"year"`
	Runtime types.Runtime `json:"runtime"`
	Genres  []string      `json:"genres"`
}
