package ratelimit

import (
	"context"
	"time"
)

type Limiter struct{ ticker *time.Ticker }

func New(interval time.Duration) *Limiter {
	if interval <= 0 {
		interval = time.Millisecond
	}
	return &Limiter{ticker: time.NewTicker(interval)}
}

func (l *Limiter) Wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-l.ticker.C:
		return nil
	}
}

func (l *Limiter) Close() { l.ticker.Stop() }
