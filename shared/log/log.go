package log

import (
	"log/slog"
	"os"
)

func Init(level slog.Level, version string, env string) {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	}).WithAttrs([]slog.Attr{
		slog.String("version", version),
		slog.String("env", env),
	})))
}
