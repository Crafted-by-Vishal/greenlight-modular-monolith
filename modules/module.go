package modules

import (
	"context"
	"greenlight/modules/contracts"
	"greenlight/shared/mux"
)

type Module interface {
	Name() string
	Init(context.Context) error
	// to register itself with shared global modules/[contracts.Contracts]
	Register(context.Context, *contracts.Contracts) error
	// to register it's exposed apis with shared global shared/[mux.Mux]
	RegisterRoutes(context.Context, *mux.Mux) error
}
