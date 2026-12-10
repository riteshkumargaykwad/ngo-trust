package jobs

import (
	"context"
	"log/slog"

	"github.com/trust-ngo/backend/internal/services"
)

// emailBatch is how many emails one run sends at most.
const emailBatch = 20

// EmailWorkerRun returns the function the scheduler calls: it drains the outbox batch by batch.
func EmailWorkerRun(svc *services.EmailService, log *slog.Logger) func(context.Context) error {
	return func(ctx context.Context) error {
		for {
			sent, err := svc.ProcessDue(ctx, emailBatch)
			if err != nil {
				return err
			}
			if sent > 0 {
				log.Info("emails sent", "count", sent)
			}
			if sent < emailBatch || ctx.Err() != nil {
				return nil
			}
		}
	}
}
