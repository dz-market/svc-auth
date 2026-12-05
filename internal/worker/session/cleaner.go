package session

import (
	"context"
	"log/slog"
	"time"
)

type Repository interface {
	DeleteInactive(ctx context.Context, cutoff time.Time, limit int) (int64, error)
}

type Options struct {
	Repo      Repository
	Log       *slog.Logger
	Retention time.Duration
	Interval  time.Duration
	BatchSize int
}

type Cleaner struct {
	repo      Repository
	log       *slog.Logger
	retention time.Duration
	interval  time.Duration
	batchSize int
}

func NewCleaner(opts Options) *Cleaner {
	return &Cleaner{
		repo:      opts.Repo,
		log:       opts.Log,
		retention: opts.Retention,
		interval:  opts.Interval,
		batchSize: opts.BatchSize,
	}
}

func (c *Cleaner) Run(ctx context.Context) error {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for ctx.Err() == nil {
		if err := c.cleanup(ctx); err != nil && ctx.Err() == nil {
			c.log.ErrorContext(ctx, "session cleanup failed", slog.Any("err", err))
		}

		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}

	return nil
}

func (c *Cleaner) cleanup(ctx context.Context) error {
	cutoff := time.Now().UTC().Add(-c.retention)

	for ctx.Err() == nil {
		deleted, err := c.repo.DeleteInactive(ctx, cutoff, c.batchSize)
		if err != nil {
			return err
		}

		if deleted < int64(c.batchSize) {
			return nil
		}
	}

	return ctx.Err()
}
