package main

import (
	"context"
	"time"
)

// ProcessTask simulates a long-running task taking `duration` to complete.
// It must listen to `ctx.Done()`. If the context is cancelled or times out
// before the task finishes, it must return `ctx.Err()`. Otherwise, it returns nil.
func ProcessTask(ctx context.Context, duration time.Duration) error {
	// TODO: Implement using select with time.After and ctx.Done()
	return nil
}

// ProcessBatchWithTimeout runs a series of tasks sequentially.
// It must create a child context with a timeout of `limit`.
// If any task fails or the timeout is reached during execution,
// it should return the number of successfully completed tasks and the context error.
// Otherwise, it returns the total number of tasks and nil.
func ProcessBatchWithTimeout(parentCtx context.Context, tasks []time.Duration, limit time.Duration) (int, error) {
	// TODO: Create a context with timeout using context.WithTimeout. Ensure to defer the cancel func!
	// TODO: Sequentially process each task using ProcessTask (passing the timeout context).
	// TODO: Keep track of successfully completed tasks and return immediately if an error occurs.
	return 0, nil
}
