package app

import (
	"context"
	"greenlight/shared/background"
)

type MoviesRepository interface {
	CreateMovie(ctx context.Context, movie CreateMovie) (Movie, error)
	GetMovieByID(ctx context.Context, movieID int64) (Movie, error)
}

type Service struct {
	moviesRepo MoviesRepository

	background *background.Background
}

func NewService(
	background *background.Background,

	moviesRepo MoviesRepository,
) *Service {

	if background == nil {
		panic("background cannot be nil")
	}

	if moviesRepo == nil {
		panic("movies repository cannot be nil")
	}

	return &Service{
		background: background,

		moviesRepo: moviesRepo,
	}
}
