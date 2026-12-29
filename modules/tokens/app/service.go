package app

import (
	"context"
	"greenlight/config"
	"greenlight/shared/background"
	"greenlight/shared/types"
)

type TokensRepository interface {
	SetToken(ctx context.Context, token types.Token) error
}

type Service struct {
	background *background.Background
	config     config.Config

	tokensRepo TokensRepository

	modulesContracts ModulesContracts
}

func NewService(
	background *background.Background,
	config config.Config,

	tokensRepo TokensRepository,

	contracts ModulesContracts,
) *Service {
	if background == nil {
		panic("background cannot be nil")
	}

	return &Service{
		background: background,
		config:     config,

		tokensRepo: tokensRepo,

		modulesContracts: contracts,
	}
}
