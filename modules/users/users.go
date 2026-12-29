package users

import (
	"context"
	"database/sql"
	"greenlight/modules/contracts"
	"greenlight/modules/users/adapters/db"
	"greenlight/modules/users/api/http"
	"greenlight/modules/users/api/module"
	"greenlight/modules/users/app"
	"greenlight/shared/background"
	"greenlight/shared/mux"
)

type Module struct {
	background *background.Background

	service *app.Service
	handler *http.Handler
	db      *sql.DB

	modulesContracts *contracts.Contracts
}

func NewModule(background *background.Background, db *sql.DB, contracts *contracts.Contracts) *Module {
	return &Module{background: background, db: db, modulesContracts: contracts}
}

// Init implements [modules.Module].
func (m *Module) Init(context.Context) error {
	usersRepo := db.NewUserRepository(m.db)
	registerUserRepo := db.NewRegisterUserRepository(m.db)
	permissionsRepo := db.NewPermissionsiesRepository(m.db)
	m.service = app.NewService(
		m.background,
		usersRepo,
		permissionsRepo,
		registerUserRepo,
		m.modulesContracts,
	)
	m.handler = http.NewHandler(m.service)
	return nil
}

// Name implements [modules.Module].
func (m *Module) Name() string {
	return "users"
}

// Register implements [modules.Module].
func (m *Module) Register(ctx context.Context, contracts *contracts.Contracts) error {
	contracts.UsersContract = module.New(m.service)
	return nil
}

// RegisterRoutes implements [modules.Module].
func (m *Module) RegisterRoutes(ctx context.Context, mux *mux.Mux) error {
	return http.Register(ctx, mux, m.handler)
}
