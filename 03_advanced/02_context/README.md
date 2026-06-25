# Module 15: The Context Package 🌐

In Go, the `context` package is standard for managing request lifecycles, carrying deadlines, cancellation signals, and request-scoped values across API boundaries and goroutines.

## Concepts

### 1. The Context Interface
A `Context` tells you if it has been cancelled (via the `Done()` channel) and why (via the `Err()` method).
```go
type Context interface {
    Done() <-chan struct{}
    Err() error
    Deadline() (deadline time.Time, ok bool)
    Value(key any) any
}
```

### 2. Creating Contexts
- **`context.Background()`**: Returns an empty context. Typically used as the root context (e.g., in `main` or tests).
- **`context.TODO()`**: An empty context placeholder when you are unsure what context to use.

### 3. Deriving Contexts
You create child contexts using wrapping functions that return a new context and a cancel/cleanup function:

- **Cancellation (`WithCancel`)**:
  ```go
  ctx, cancel := context.WithCancel(context.Background())
  defer cancel() // Releases resources when done
  ```
- **Timeout (`WithTimeout`)**:
  ```go
  ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
  defer cancel()
  ```

### 4. Listening for Cancellation
Long-running functions should check `ctx.Done()` periodically or inside a `select` statement to return early if the caller is no longer waiting.
```go
select {
case <-time.After(500 * time.Millisecond):
    // Task finished!
case <-ctx.Done():
    // Context was cancelled or timed out! Return the error.
    return ctx.Err()
}
```

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/03_advanced/02_context/exercise.go).
2. Complete the tasks marked with `TODO`:
   - Implement `ProcessTask(ctx context.Context, duration time.Duration) error`. Simulate a task taking `duration` to complete. If the context is cancelled/timed out before the duration elapses, return `ctx.Err()`. Otherwise return `nil`.
   - Implement `ProcessBatchWithTimeout(parentCtx context.Context, tasks []time.Duration, limit time.Duration) (int, error)`. Given a slice of durations representing individual tasks, process them sequentially. Enforce a total execution timeout equal to `limit` using a derived timeout context. Return the count of tasks successfully completed and any error if a timeout or cancellation occurs.
3. Run the unit tests:
   ```bash
   go test -v
   ```
