# Module 14: Concurrency Patterns 🏗️

As concurrency grows, we need standard patterns to coordinate goroutines. This module covers **Worker Pools** (to limit resource consumption) and synchronization primitives from the standard library's `sync` package: **`sync.WaitGroup`** and **`sync.Mutex`**.

## Concepts

### 1. Worker Pools
A worker pool is a set of goroutines that process tasks from a shared queue. It avoids spawning a massive number of short-lived goroutines and limits concurrency.
```go
func Worker(id int, jobs <-chan int, results chan<- int) {
    for j := range jobs {
        results <- j * 2
    }
}
```

### 2. sync.WaitGroup
A `sync.WaitGroup` waits for a collection of goroutines to finish.
- `wg.Add(n)`: Increment the counter by `n` (number of goroutines to wait for).
- `wg.Done()`: Decrement the counter when a goroutine completes. (Usually deferred).
- `wg.Wait()`: Blocks the calling goroutine until the counter is 0.

### 3. sync.Mutex (Mutual Exclusion)
When multiple goroutines access a shared variable concurrently and at least one write occurs, a **race condition** happens. A `sync.Mutex` ensures that only one goroutine can access the critical section at a time using `Lock()` and `Unlock()`:
```go
type Counter struct {
    mu    sync.Mutex
    value int
}

func (c *Counter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.value++
}
```

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/03_advanced/01_concurrency_patterns/exercise.go).
2. Complete the tasks marked with `TODO`:
   - Implement `Worker(id int, jobs <-chan int, results chan<- int)` which reads jobs, calculates `job * 2`, and writes it to `results`.
   - Implement `RunWorkerPool(numWorkers int, jobSlice []int) []int` which initializes channels, spawns `numWorkers` instances of `Worker` concurrently, sends jobs to the channel, closes the jobs channel, collects results, and returns them.
   - Implement a thread-safe counter `SafeCounter` struct containing a `sync.Mutex` and an `int` value. Write its `Increment()` and `Value() int` methods.
3. Run the unit tests:
   ```bash
   go test -v
   ```
