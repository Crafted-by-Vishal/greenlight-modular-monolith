package module

import (
	"context"
	"greenlight/modules/users/api/contract"
	"greenlight/modules/users/app"
	"greenlight/shared/types"
)

type Module struct {
	service *app.Service
}

func New(service *app.Service) *Module {
	if service == nil {
		panic("service cannot be nil")
	}

	return &Module{service: service}
}

// PingUsers implements [contract.UsersContract].
func (m *Module) PingUsers(contract.PingUsersRequest) error {
	return nil
}

func (m *Module) GetUserByEmail(ctx context.Context, email string) (types.User, error) {
	return m.service.GetUserByEmail(ctx, email)
}

func (m *Module) GetUserByID(ctx context.Context, userID types.UserID) (types.User, error) {
	return m.service.GetUserByID(ctx, userID)
}

func (m *Module) GetPermissionsByUserID(ctx context.Context, userID types.UserID) ([]types.Permission, error) {
	return m.service.GetPermissionsByUserID(ctx, userID)
}
