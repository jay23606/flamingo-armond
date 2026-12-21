package logging

import (
	"context"
	"log/slog"

	"github.com/rotisserie/eris"
)

// JSON log aggregators can index structured error chains without re-parsing free-form strings.
func LogError(ctx context.Context, logger *slog.Logger, msg string, err error, attrs ...slog.Attr) {
	logAt(ctx, logger, slog.LevelError, msg, err, attrs...)
}

// Client-attributable failures need error chains for debugging without paging operators.
func LogWarn(ctx context.Context, logger *slog.Logger, msg string, err error, attrs ...slog.Attr) {
	logAt(ctx, logger, slog.LevelWarn, msg, err, attrs...)
}

func logAt(ctx context.Context, logger *slog.Logger, level slog.Level, msg string, err error, attrs ...slog.Attr) {
	if err == nil {
		return
	}
	if logger == nil {
		logger = slog.Default()
	}
	all := []slog.Attr{slog.Any("error_chain", eris.ToJSON(err, true))}
	all = append(all, attrs...)
	logger.LogAttrs(ctx, level, msg, all...)
}
