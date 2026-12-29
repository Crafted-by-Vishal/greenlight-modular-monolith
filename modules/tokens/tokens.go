package tokens

import (
	"context"
	"database/sql"
	"greenlight/config"
	"greenlight/modules/contracts"
	"greenlight/modules/tokens/adapters/db"
	"greenlight/modules/tokens/api/http"
	"greenlight/modules/tokens/api/module"
	"greenlight/modules/tokens/app"
	"greenlight/shared/background"
	"greenlight/shared/mux"
)

type Module struct {
	background *background.Background
	config     config.Config

	service *app.Service
	handler *http.Handler
	db      *sql.DB

	modulesContracts *contracts.Contracts
}

func NewModule(background *background.Background, config config.Config, db *sql.DB, contracts *contracts.Contracts) *Module {
	if background == nil {
		panic("background cannot be nil")
	}
	if db == nil {
		panic("db cannot be nil")
	}

	return &Module{
		background:       background,
		config:           config,
		db:               db,
		modulesContracts: contracts,
	}
}

// Init implements [modules.Module].
func (m *Module) Init(context.Context) error {
	tokensRepo := db.NewTokensRepository(m.db)
	m.service = app.NewService(m.background, m.config, tokensRepo, m.modulesContracts)
	m.handler = http.NewHandler(m.service)
	return nil
}

// Name implements [modules.Module].
func (m *Module) Name() string {
	return "tokens"
}

// Register implements [modules.Module].
func (m *Module) Register(ctx context.Context, contracts *contracts.Contracts) error {
	contracts.TokensContract = module.New(m.service)
	return nil
}

// RegisterRoutes implements [modules.Module].
func (m *Module) RegisterRoutes(ctx context.Context, mux *mux.Mux) error {
	http.Register(ctx, mux, m.handler)
	return nil
}
