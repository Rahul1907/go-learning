package main

import (
	"sync"
)

// Worker reads jobs from the jobs channel, processes them, and sends the result to the results channel.
func Worker(id int, jobs <-chan int, results chan<- int) {
	for job := range jobs {
		results <- job * 2
	}
}

// RunWorkerPool executes workers concurrently.
func RunWorkerPool(numWorkers int, jobSlice []int) []int {
	n := len(jobSlice)
	jobs := make(chan int, n)
	results := make(chan int, n)

	var wg sync.WaitGroup

	// Spawn workers
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			Worker(id, jobs, results)
		}(w)
	}

	// Feed jobs
	for _, job := range jobSlice {
		jobs <- job
	}
	close(jobs)

	// Close results channel when all workers are done
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var got []int
	for res := range results {
		got = append(got, res)
	}

	return got
}

// SafeCounter is a thread-safe counter.
type SafeCounter struct {
	mu    sync.Mutex
	value int
}

// Increment increments the counter value by 1.
func (c *SafeCounter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

// Value returns the current counter value.
func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}
