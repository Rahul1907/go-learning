package main

import (
	"sort"
	"sync"
	"testing"
	"time"
)

func TestRunWorkerPool(t *testing.T) {
	jobs := []int{1, 2, 3, 4, 5}
	got := RunWorkerPool(3, jobs)

	sort.Ints(got)
	want := []int{2, 4, 6, 8, 10}

	if len(got) != len(want) {
		t.Fatalf("got result size %d; want %d (values: %v)", len(got), len(want), got)
	}

	for i, v := range got {
		if v != want[i] {
			t.Errorf("result[%d] = %d; want %d", i, v, want[i])
		}
	}
}

func TestSafeCounter(t *testing.T) {
	c := &SafeCounter{}
	var wg sync.WaitGroup

	numGoroutines := 100
	incrementsPerGoroutine := 100

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < incrementsPerGoroutine; j++ {
				c.Increment()
			}
		}()
	}

	// Wait with a timeout
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// success
	case <-time.After(2 * time.Second):
		t.Fatal("Timeout waiting for SafeCounter tests to finish. Possible deadlock?")
	}

	want := numGoroutines * incrementsPerGoroutine
	got := c.Value()
	if got != want {
		t.Errorf("SafeCounter.Value() = %d; want %d", got, want)
	}
}
