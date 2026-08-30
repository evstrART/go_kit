package clean

import (
	"context"
	"time"

	"github.com/evstrART/go_kit/logger"
)

type Worker struct {
	cleanDelay     time.Duration
	cleanerService CleanerService
}

func NewWorker(
	cleanDelay time.Duration,
	cleanerService CleanerService,
) *Worker {
	return &Worker{
		cleanDelay:     cleanDelay,
		cleanerService: cleanerService,
	}
}

func (w *Worker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.cleanDelay)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info(ctx, "ctx end, shutdown event cleaner...")

			return nil
		case <-ticker.C:
			logger.Info(ctx, "event cleaner start processing")

			err := w.cleanerService.DeleteEventsFromOutbox(ctx)
			if err != nil {
				logger.Error(
					ctx, logger.P0,
					"send events from outbox",
					logger.ErrorLabel, err,
				)
			}

			logger.Info(ctx, "event cleaner end processing")
		}
	}
}
