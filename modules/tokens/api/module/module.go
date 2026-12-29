package module

import (
	"context"
	"greenlight/modules/tokens/app"
	"greenlight/shared/types"
)

type Module struct {
	service *app.Service
}

func New(service *app.Service) *Module {
	if service == nil {
		panic("service cannot be nil")
	}

	return &Module{
		service: service,
	}
}

func (m *Module) ValidateToken(ctx context.Context, token string) error {

	return m.service.ValidateToken(ctx, token)
}

func (m *Module) TokenHashFromToken(ctx context.Context, token string) ([]byte, error) {

	return m.service.TokenHashFromToken(ctx, token)
}

func (m *Module) VerifyJWT(ctx context.Context, token string) (types.UserID, error) {
	return m.service.VerifyJWT(ctx, token)
}
