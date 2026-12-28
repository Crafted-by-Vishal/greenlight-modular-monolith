package app

import (
	"context"
	"greenlight/config"
	"greenlight/shared/types"
	"sync"
)

type TokensRepository interface {
	SetToken(ctx context.Context, token types.Token) error
}

type Service struct {
	background *sync.WaitGroup
	config     config.Config

	tokensRepo TokensRepository

	modulesContracts ModulesContracts
}

func NewService(
	background *sync.WaitGroup,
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
