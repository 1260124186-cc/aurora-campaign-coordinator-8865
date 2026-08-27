package executor

import (
	"context"
	"time"
)

// WithExecutionDeadline wraps the caller's context with an execution timeout.
// The parent context is preserved so that request cancellation (e.g. client
// disconnect) propagates into the execution and prevents a run from reporting
// success after the caller has already given up.
func WithExecutionDeadline(parent context.Context, seconds int) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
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
