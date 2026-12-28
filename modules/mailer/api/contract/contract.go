package contract

import "context"

type MailerContract interface {
	SendUserWelcomeEmail(ctx context.Context, email string, plainTextToken string, userID int64) error
	SendUserActivationEmail(ctx context.Context, email string, plainTextToken string, userID int64) error
	SendPasswordResetEmail(ctx context.Context, email string, plainTextToken string) error
}
