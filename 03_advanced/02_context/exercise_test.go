package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestProcessTask(t *testing.T) {
	// Case 1: completes successfully
	ctx := context.Background()
	err := ProcessTask(ctx, 5*time.Millisecond)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Case 2: cancelled externally
	ctxCancel, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(2 * time.Millisecond)
		cancel()
	}()
	err = ProcessTask(ctxCancel, 20*time.Millisecond)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}

	// Case 3: times out
	ctxTimeout, cancelTimeout := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancelTimeout()
	err = ProcessTask(ctxTimeout, 50*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected context.DeadlineExceeded, got %v", err)
	}
}

func TestProcessBatchWithTimeout(t *testing.T) {
	tasks := []time.Duration{
		5 * time.Millisecond,
		5 * time.Millisecond,
		5 * time.Millisecond,
	}

	// Case 1: All tasks complete in time
	completed, err := ProcessBatchWithTimeout(context.Background(), tasks, 50*time.Millisecond)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if completed != 3 {
		t.Errorf("expected 3 completed tasks, got %d", completed)
	}

	// Case 2: Timeout limits completion
	// 3 tasks * 5ms = 15ms. Limit is 8ms. Should complete 1 task, and fail on second.
	completed, err = ProcessBatchWithTimeout(context.Background(), tasks, 8*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected context.DeadlineExceeded, got %v", err)
	}
	if completed != 1 {
		t.Errorf("expected 1 completed task, got %d", completed)
	}
}
