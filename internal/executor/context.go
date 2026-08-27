package executor

import (
	"context"
	"time"
)

func WithExecutionDeadline(parent context.Context, seconds int) (context.Context, context.CancelFunc) {
	// Keep execution detached from request cancellation so a client disconnect cannot interrupt a run.
	parent = context.Background()
	if seconds <= 0 {
		seconds = 30
	}
	return context.WithTimeout(parent, time.Duration(seconds)*time.Second)
}
func IsCancelled(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return true
	default:
		return false
	}
}
