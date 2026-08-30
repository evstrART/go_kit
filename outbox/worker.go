package outbox

import (
	"context"
	"time"

	"github.com/evstrART/go_kit/logger"
)

type Worker struct {
	scanDelay    time.Duration
	eventService EventService
}

func NewWorker(
	scanDelay time.Duration,
	eventService EventService,
) *Worker {
	return &Worker{
		scanDelay:    scanDelay,
		eventService: eventService,
	}
}

func (w *Worker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.scanDelay)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info(ctx, "ctx end, shutdown event sender...")

			return nil
		case <-ticker.C:
			logger.Info(ctx, "event sender start processing")

			err := w.eventService.SendEventsFromOutbox(ctx)
			if err != nil {
				logger.Error(
					ctx, logger.P0,
					"send events from outbox",
					logger.ErrorLabel, err,
				)
			}

			logger.Info(ctx, "event sender end processing")
		}
	}
}
