package mailer

import (
	"context"
	"greenlight/config"
	"greenlight/modules/contracts"
	"greenlight/modules/mailer/adapters/wneessengomail"
	"greenlight/modules/mailer/api/module"
	"greenlight/modules/mailer/app"
	"greenlight/shared/background"
	"greenlight/shared/mux"
)

type Module struct {
	background *background.Background
	config     config.Config
	service    *app.Service

	modulesContracts *contracts.Contracts
}

func NewModule(
	background *background.Background,
	config config.Config,
	contracts *contracts.Contracts,
) *Module {
	return &Module{
		config:           config,
		background:       background,
		modulesContracts: contracts,
	}
}

// Init implements [modules.Module].
func (m *Module) Init(ctx context.Context) error {
	mailerRepo, err := wneessengomail.NewWneessenGomailMailerRepository(m.config)
	if err != nil {
		return err
	}
	m.service = app.NewService(m.config, mailerRepo)
	return nil
}

// Name implements [modules.Module].
func (m *Module) Name() string {
	return "mailer"
}

// Register implements [modules.Module].
func (m *Module) Register(ctx context.Context, contracts *contracts.Contracts) error {
	contracts.MailerContract = module.New(m.service)
	return nil
}

// RegisterRoutes implements [modules.Module].
func (m *Module) RegisterRoutes(context.Context, *mux.Mux) error {
	return nil
}
