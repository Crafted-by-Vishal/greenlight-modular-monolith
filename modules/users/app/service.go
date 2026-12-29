package app

import (
	"greenlight/shared/background"
)

type Service struct {
	usersRepo        UsersRepository
	permissionsRepo  PermissionsRepository
	registerUserRepo RegisterUserRepository

	background *background.Background

	modulesContracts ModulesContracts
}

func NewService(
	background *background.Background,

	usersRepo UsersRepository,
	permissionsRepo PermissionsRepository,
	registerUserRepo RegisterUserRepository,

	modulesContracts ModulesContracts,
) *Service {

	if background == nil {
		panic("background cannot be nil")
	}

	if usersRepo == nil {
		panic("users repository cannot be nil")
	}
	if permissionsRepo == nil {
		panic("permissions repository cannot be nil")
	}
	if registerUserRepo == nil {
		panic("register user repository cannot be nil")
	}

	if modulesContracts == nil {
		panic("modules contracts cannot be nil")
	}

	return &Service{
		background: background,

		usersRepo:        usersRepo,
		permissionsRepo:  permissionsRepo,
		registerUserRepo: registerUserRepo,

		modulesContracts: modulesContracts,
	}
}
