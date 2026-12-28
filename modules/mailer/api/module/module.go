package module

import (
	"context"
	"greenlight/modules/mailer/app"
)

type Module struct {
	service *app.Service
}

func New(service *app.Service) *Module {
	return &Module{service: service}
}

// SendUserWelcomeEmail implements [contract.MailerContract].
func (m *Module) SendUserWelcomeEmail(ctx context.Context, email string, plainTextToken string, userID int64) error {
	return m.service.SendUserWelcomeEmail(ctx, email, plainTextToken, userID)
}

func (m *Module) SendUserActivationEmail(ctx context.Context, email string, plainTextToken string, userID int64) error {
	return m.service.SendUserActivationEmail(ctx, email, plainTextToken, userID)
}
func (m *Module) SendPasswordResetEmail(ctx context.Context, email string, plainTextToken string) error {
	return m.service.SendPasswordResetEmail(ctx, email, plainTextToken)
}
