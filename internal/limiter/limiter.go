package limiter

import (
	"context"

	"golang.org/x/time/rate"
)

type Limiter struct {
	l *rate.Limiter
}

func New(rps int, burst int) *Limiter {
	if rps <= 0 {
		rps = 1
	}
	if burst <= 0 {
		burst = 1
	}

	return &Limiter{
		l: rate.NewLimiter(rate.Limit(rps), burst),
	}
}

func (l *Limiter) Wait(ctx context.Context) error {
	return l.l.Wait(ctx)
}

func (l *Limiter) WaitSafe(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	return l.l.Wait(ctx)
}

func (l *Limiter) Allow() bool {
	return l.l.Allow()
}

func (l *Limiter) Reserve() *rate.Reservation {
	return l.l.Reserve()
}

func (l *Limiter) Limit() rate.Limit {
	return l.l.Limit()
}

func (l *Limiter) Burst() int {
	return l.l.Burst()
}
