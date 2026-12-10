// Package jobs holds the background workers started by cmd/api: the email outbox worker and
// the recurring-donation job. Each is a plain function so tests can call it directly.
package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// Every runs fn once at start and then every interval until ctx is cancelled. A panic or an error
// in one run is logged and never stops the loop.
func Every(ctx context.Context, name string, interval time.Duration, log *slog.Logger, fn func(context.Context) error) {
	run := func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error("job panicked", "job", name, "panic", fmt.Sprint(r))
			}
		}()
		if err := fn(ctx); err != nil && ctx.Err() == nil {
			log.Error("job failed", "job", name, "error", err)
		}
	}
	run()
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			run()
		}
	}
}
