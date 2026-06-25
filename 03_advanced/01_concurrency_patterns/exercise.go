package main

import (
	"sync"
)

// Worker reads jobs from the jobs channel, processes them (calculates job * 2),
// and sends the result to the results channel.
func Worker(id int, jobs <-chan int, results chan<- int) {
	// TODO: Loop through jobs using range and send job * 2 to results
}

// RunWorkerPool executes workers concurrently.
// It must:
// 1. Create buffered/unbuffered channels for jobs and results.
// 2. Spawn numWorkers worker goroutines. Use a sync.WaitGroup to wait for them.
// 3. Send all values from jobSlice into the jobs channel, then close it.
// 4. In a separate goroutine, wait for all workers to finish (using the WaitGroup) and close the results channel.
// 5. Read all results from the results channel and return them.
func RunWorkerPool(numWorkers int, jobSlice []int) []int {
	// TODO: Implement the worker pool setup, coordination, and collection.
	return nil
}

// SafeCounter is a thread-safe counter.
type SafeCounter struct {
	// TODO: Add sync.Mutex and value fields
}

// Increment increments the counter value by 1.
func (c *SafeCounter) Increment() {
	// TODO: Implement Increment protecting the critical section with Mutex
}

// Value returns the current counter value.
func (c *SafeCounter) Value() int {
	// TODO: Implement Value protecting the read with Mutex
	return 0
}
