package types

type Permission string

const (
	MoviesRead  Permission = "movies:read"
	MoviesWrite Permission = "movies:write"
)
