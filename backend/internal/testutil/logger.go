package testutil

import (
	"io"
	"log/slog"
)

// discardLogger returns a logger that discards everything, to keep test output clean.
func discardLogger() *slog.Logger { return slog.New(slog.NewJSONHandler(io.Discard, nil)) }
