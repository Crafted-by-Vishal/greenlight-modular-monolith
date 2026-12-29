package movies

import (
	"context"
	"database/sql"
	"greenlight/modules/auth/api/authmw"
	"greenlight/modules/contracts"
	"greenlight/modules/movies/adapters/db"
	"greenlight/modules/movies/api/http"
	"greenlight/modules/movies/app"
	"greenlight/shared/background"
	"greenlight/shared/mux"
)

type Module struct {
	background *background.Background

	authmw  *authmw.AuthMW
	handler *http.Handler
	db      *sql.DB

	modulesContracts *contracts.Contracts
}

// Init implements [modules.Module].
func (m *Module) Init(context.Context) error {
	moviesRepo := db.NewMoviesRepository(m.db)
	service := app.NewService(m.background, moviesRepo)
	m.handler = http.NewHandler(m.authmw, service)
	return nil
}

// Name implements [modules.Module].
func (m *Module) Name() string {
	return "movies"
}

// Register implements [modules.Module].
func (m *Module) Register(ctx context.Context, contracts *contracts.Contracts) error {
	return nil
}

// RegisterRoutes implements [modules.Module].
func (m *Module) RegisterRoutes(ctx context.Context, mux *mux.Mux) error {
	return http.Register(ctx, mux, m.handler)

}

func NewModule(background *background.Background, db *sql.DB, contracts *contracts.Contracts, authmw *authmw.AuthMW) *Module {
	return &Module{background: background, authmw: authmw, db: db, modulesContracts: contracts}
}
