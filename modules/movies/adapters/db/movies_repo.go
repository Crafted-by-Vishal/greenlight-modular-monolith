package db

import (
	"context"
	"database/sql"
	"errors"
	"greenlight/modules/movies/adapters/db/dbmodels"
	"greenlight/modules/movies/app"
	"greenlight/shared/types"
)

type MoviesRepository struct {
	db *sql.DB
}

func NewMoviesRepository(db *sql.DB) *MoviesRepository {
	return &MoviesRepository{db: db}
}

func (r *MoviesRepository) CreateMovie(ctx context.Context, movie app.CreateMovie) (app.Movie, error) {
	queries := dbmodels.NewQueries(r.db)
	result, err := queries.CreateMovie(ctx, dbmodels.CreateMovieParams{
		Title:   movie.Title,
		Year:    movie.Year,
		Runtime: movie.Runtime,
		Genres:  movie.Genres,
	})
	if err != nil {
		return app.Movie{}, err
	}

	return app.Movie{
		ID:        result.ID,
		CreatedAt: result.CreatedAt,
		Title:     movie.Title,
		Year:      movie.Year,
		Runtime:   movie.Runtime,
		Genres:    movie.Genres,
		Version:   result.Version,
	}, nil
}

func (r *MoviesRepository) GetMovieByID(ctx context.Context, movieID int64) (app.Movie, error) {
	queries := dbmodels.NewQueries(r.db)
	result, err := queries.GetMovieByID(ctx, movieID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return app.Movie{}, types.ErrRecordNoFound
		}
		return app.Movie{}, err
	}

	return result, nil
}
