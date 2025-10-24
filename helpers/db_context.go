package helpers

import (
	"context"
	"time"
)

func WithDBTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithTimeout(ctx, timeout)
}

func WithDefaultDBTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return WithDBTimeout(ctx, 30*time.Second)
}

func WithShortDBTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return WithDBTimeout(ctx, 10*time.Second)
}

func WithLongDBTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return WithDBTimeout(ctx, 60*time.Second)
}
