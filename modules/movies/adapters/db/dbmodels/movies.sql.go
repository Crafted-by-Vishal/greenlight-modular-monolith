package dbmodels

import (
	"context"
	"greenlight/modules/movies/app"
	"greenlight/shared/types"
	"time"

	"github.com/lib/pq"
)

const createMovie = `--name: CreateMovie
INSERT INTO movies (title, year, runtime, genres) 
VALUES ($1, $2, $3, $4)
RETURNING id, created_at, version
`

type CreateMovieParams struct {
	Title   string
	Year    int
	Runtime types.Runtime
	Genres  []string
}

type CreateMovieResult struct {
	ID        int
	CreatedAt time.Time
	Version   int
}

func (q *Queries) CreateMovie(ctx context.Context, arg CreateMovieParams) (CreateMovieResult, error) {
	var result CreateMovieResult
	err := q.db.QueryRowContext(ctx, createMovie,
		arg.Title,
		arg.Year,
		arg.Runtime,
		pq.Array(arg.Genres),
	).Scan(&result.ID, &result.CreatedAt, &result.Version)
	if err != nil {
		return CreateMovieResult{}, err
	}

	return result, nil
}

const getMovieByID = `--name: GetMovieByID
SELECT id, title, year, runtime, genres, created_at, version
FROM movies
WHERE id = $1
`

func (q *Queries) GetMovieByID(ctx context.Context, movieID int64) (app.Movie, error) {
	var movie app.Movie

	err := q.db.QueryRowContext(ctx, getMovieByID, movieID).Scan(
		&movie.ID,
		&movie.Title,
		&movie.Year,
		&movie.Runtime,
		pq.Array(&movie.Genres),
		&movie.CreatedAt,
		&movie.Version,
	)

	return movie, err
}
