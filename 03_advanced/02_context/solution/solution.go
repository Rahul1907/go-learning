package main

import (
	"context"
	"time"
)

// ProcessTask simulates a long-running task.
func ProcessTask(ctx context.Context, duration time.Duration) error {
	select {
	case <-time.After(duration):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ProcessBatchWithTimeout runs a series of tasks sequentially.
func ProcessBatchWithTimeout(parentCtx context.Context, tasks []time.Duration, limit time.Duration) (int, error) {
	ctx, cancel := context.WithTimeout(parentCtx, limit)
	defer cancel()

	completed := 0
	for _, taskDuration := range tasks {
		err := ProcessTask(ctx, taskDuration)
		if err != nil {
			return completed, err
		}
		completed++
	}

	return completed, nil
}
