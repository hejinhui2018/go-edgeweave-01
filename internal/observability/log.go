package observability

import (
	"log/slog"
	"os"
)

func NewLogger(level slog.Level) *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	return slog.New(handler)
}

func WithRelease(logger *slog.Logger, releaseID, requestID string) *slog.Logger {
	return logger.With("release_id", releaseID, "request_id", requestID)
}
