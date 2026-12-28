package http

import (
	"context"
	"greenlight/modules/movies/app"
	"greenlight/shared/json"
	"greenlight/shared/validators"
	"net/http"
	"strconv"
)

func (h *Handler) CreateMovieHandler(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {
	var input CreateMovieRequest
	err := json.ReadJSON(w, r, &input)
	if err != nil {
		return r, err
	}

	movie, err := h.service.CreateMovie(ctx, app.CreateMovie{
		Title:   input.Title,
		Year:    input.Year,
		Runtime: input.Runtime,
		Genres:  input.Genres,
	})
	if err != nil {
		return r, err
	}

	err = json.WriteJSON(w, http.StatusCreated, CreateMovie201Response{MovieID: movie.ID}, nil)

	return r, err
}

func (h *Handler) GetMovieHandler(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {

	movieIDStr := r.PathValue("id")
	movieID, err := strconv.ParseInt(movieIDStr, 10, 64)
	if err != nil {
		verr := validators.New()
		verr.AddError("id", "invalid movie id")
		return r, verr.ValidatorError()
	}

	movie, err := h.service.GetMovieByID(ctx, movieID)
	if err != nil {
		return r, err
	}

	err = json.WriteJSON(w, http.StatusOK, movie, nil)

	return r, err
}
