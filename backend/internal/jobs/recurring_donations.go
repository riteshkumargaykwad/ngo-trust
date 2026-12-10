package jobs

import (
	"context"
	"log/slog"

	"github.com/trust-ngo/backend/internal/services"
)

// RecurringRun returns the function the scheduler calls to bill due monthly gifts.
func RecurringRun(svc *services.SubscriptionService, log *slog.Logger) func(context.Context) error {
	return func(ctx context.Context) error {
		n, err := svc.RunDue(ctx)
		if err != nil {
			return err
		}
		if n > 0 {
			log.Info("recurring donations created", "count", n)
		}
		return nil
	}
}
