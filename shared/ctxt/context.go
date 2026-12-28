package ctxt

import (
	"context"
	"greenlight/shared/types"
	"log/slog"
	"uuid"
)

type ctxKey int

const (
	loggerKey ctxKey = iota
	correlationKey
	userKey
)

func LoggerFromContext(ctx context.Context) *slog.Logger {
	if logger, ok := ctx.Value(loggerKey).(*slog.Logger); ok {
		return logger
	}

	return slog.Default()
}

func ContextWithLogger(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}
func ContextWithCorrelation(ctx context.Context, correlation string) context.Context {
	return context.WithValue(ctx, correlationKey, correlation)
}
func ContextWithUser(ctx context.Context, user *types.User) context.Context {
	return context.WithValue(ctx, userKey, user)
}
func UserFromContext(ctx context.Context) *types.User {
	if user, ok := ctx.Value(userKey).(*types.User); ok && user != nil {
		return user
	}
	return nil
}

func CorrelationIDFromContext(ctx context.Context) string {
	if cid, ok := ctx.Value(correlationKey).(string); ok {
		return cid
	}

	LoggerFromContext(ctx).Warn("correlation id was not found in context")

	return "gen_" + uuid.New().String()
}
