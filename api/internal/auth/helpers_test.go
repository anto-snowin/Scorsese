package auth_test

import (
	"io"
	"log/slog"
)

// newTestLogger returns a logger that discards output, for tests.
func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
