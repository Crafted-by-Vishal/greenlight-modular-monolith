package app

import (
	"context"
	"errors"
	"greenlight/shared/types"
	"greenlight/shared/validators"
	"time"
)

type CreateMovie struct {
	Title   string
	Year    int
	Runtime types.Runtime
	Genres  []string
	validators.Validator
}

type Movie struct {
	ID        int
	CreatedAt time.Time
	Title     string
	Year      int
	Runtime   types.Runtime
	Genres    []string
	Version   int
}

func (r *CreateMovie) Validate() error {
	r.Check(r.Title != "", "title", "must be provided")
	r.Check(len(r.Title) <= 500, "title", "must not be more than 500 bytes long")

	r.Check(r.Year != 0, "year", "must be provided")
	r.Check(r.Year >= 1888, "year", "must be greater than 1888")
	r.Check(r.Year <= time.Now().Year(), "year", "must not be in the future")

	r.Check(r.Runtime != 0, "runtime", "must be provided")
	r.Check(r.Runtime > 0, "runtime", "must be a positive number")

	r.Check(r.Genres != nil, "genres", "must be provided")
	r.Check(len(r.Genres) >= 1, "genres", "must contain at least 1 genre")
	r.Check(len(r.Genres) <= 5, "genres", "must not contain more than 5 genres")
	r.Check(validators.Unique(r.Genres), "genres", "must not contain duplicate values")

	return r.ValidatorError()
}

func (s *Service) CreateMovie(ctx context.Context, movie CreateMovie) (Movie, error) {
	if err := movie.Validate(); err != nil {
		return Movie{}, err
	}

	m, err := s.moviesRepo.CreateMovie(ctx, movie)
	if err != nil {
		return Movie{}, err
	}

	return m, nil
}

func (s *Service) GetMovieByID(ctx context.Context, movieID int64) (Movie, error) {
	if movieID < 0 {
		return Movie{}, types.NewInvalidInputError("invalid_movie_id", "invalid movie id")
	}

	m, err := s.moviesRepo.GetMovieByID(ctx, movieID)
	if err != nil {
		if errors.Is(err, types.ErrRecordNoFound) {
			return Movie{}, types.NewNotFoundError("movie_not_found", "movie with id=%d not found", movieID)
		}

		return Movie{}, err
	}

	return m, nil
}
