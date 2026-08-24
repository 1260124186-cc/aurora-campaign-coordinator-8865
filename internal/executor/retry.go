package executor

import (
	"context"
	"fmt"
	"time"
)

type RetryPolicy struct {
	Attempts int           `json:"attempts"`
	Pause    time.Duration `json:"pause"`
}

func DefaultRetryPolicy() RetryPolicy { return RetryPolicy{Attempts: 2, Pause: 2 * time.Millisecond} }

func Retry(ctx context.Context, policy RetryPolicy, action func() error) error {
	if policy.Attempts < 1 {
		policy.Attempts = 1
	}
	var last error
	for attempt := 1; attempt <= policy.Attempts; attempt++ {
		if err := action(); err == nil {
			return nil
		} else {
			last = err
		}
		if attempt == policy.Attempts {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(policy.Pause):
		}
	}
	return fmt.Errorf("action failed after %d attempts: %w", policy.Attempts, last)
}

func Backoff(policy RetryPolicy, attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	return policy.Pause * time.Duration(attempt)
}
