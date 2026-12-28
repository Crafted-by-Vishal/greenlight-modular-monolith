package app

import (
	"context"
	"greenlight/config"
)

type Service struct {
	config config.Config

	mailerRepo MailerRepository
}

func NewService(config config.Config, mailerRepo MailerRepository) *Service {
	if mailerRepo == nil {
		panic("mailerRepo cannot be nil")
	}

	return &Service{config: config, mailerRepo: mailerRepo}
}

type MailerRepository interface {
	SendEmail(ctx context.Context, sender string, recepient string, templateFile string, data any) error
}

func (s Service) SendUserWelcomeEmail(ctx context.Context, email string, token string, userID int64) error {
	return s.mailerRepo.SendEmail(ctx, s.config.Smtp.Sender, email, "user_welcome.tmpl", map[string]any{
		"activationToken": token,
		"userID":          userID,
	})
}
func (s Service) SendUserActivationEmail(ctx context.Context, email string, token string, userID int64) error {
	return s.mailerRepo.SendEmail(ctx, s.config.Smtp.Sender, email, "token_activation.tmpl", map[string]any{
		"activationToken": token,
		"userID":          userID,
	})
}
func (s Service) SendPasswordResetEmail(ctx context.Context, email string, token string) error {
	return s.mailerRepo.SendEmail(ctx, s.config.Smtp.Sender, email, "token_password_reset.tmpl", map[string]any{
		"passwordResetToken": token,
	})
}
