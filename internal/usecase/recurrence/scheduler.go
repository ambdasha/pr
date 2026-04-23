package recurrence

import (
	"context"
	"log/slog"
	"time"
)

type Scheduler struct {
	usecase Usecase
	logger  *slog.Logger
	ticker  *time.Ticker
}

func NewScheduler(usecase Usecase, logger *slog.Logger, interval time.Duration) *Scheduler {
	return &Scheduler{
		usecase: usecase,
		logger:  logger,
		ticker:  time.NewTicker(interval),
	}
}

func (s *Scheduler) Run(ctx context.Context) {
	defer s.ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-s.ticker.C:
			if err := s.usecase.GenerateDueTasks(ctx, now.UTC()); err != nil {
				s.logger.Error("generate recurring tasks", "error", err)
			}
		}
	}
}