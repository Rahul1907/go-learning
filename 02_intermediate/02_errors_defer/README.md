# Module 09: Errors & Defer 🛡️

Go handles error conditions explicitly instead of using exception mechanisms (`try-catch`). In addition, the `defer` keyword provides a clean way to ensure cleanup actions are run before a function returns.

## Concepts

### 1. Errors in Go
Errors are values in Go. The built-in `error` type is a simple interface:
```go
type error interface {
    Error() string
}
```
You can create a basic error using `errors.New` or `fmt.Errorf`:
```go
import "errors"

func check(x int) error {
    if x < 0 {
        return errors.New("negative value")
    }
    return nil
}
```
You can also define **custom error types** by implementing the `Error() string` method on your own struct:
```go
type QueryError struct {
    Query string
    Err   error
}

func (e *QueryError) Error() string {
    return fmt.Sprintf("query %q failed: %v", e.Query, e.Err)
}
```

### 2. Defer
A `defer` statement schedules a function call to be run after the surrounding function returns. 
- Deferred arguments are evaluated immediately, but the function call is not executed until the surrounding function returns.
- If you defer multiple function calls, they are executed in **LIFO** (Last In, First Out) order.
- Typical use cases include closing database connections, unlocking mutexes, or closing files:
```go
func ReadFile(filename string) {
    f, err := os.Open(filename)
    if err != nil {
        return
    }
    defer f.Close() // Guaranteed to run when ReadFile exits

    // read file ...
}
```

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/02_intermediate/02_errors_defer/exercise.go).
2. Complete the tasks marked with `TODO`:
   - Define a custom error struct `ErrInvalidScore` with a field `Score int`. Implement the `Error() string` method returning: `"invalid score: <Score>, must be between 0 and 100"`.
   - Implement `ValidateScore(score int) error` which returns a pointer to an `ErrInvalidScore` if `score` is not between 0 and 100 inclusive, and `nil` if valid.
   - Implement `SafeExecute(action func() error, log *[]string) error` which executes the `action` function and returns its error. Use the `defer` statement to append the string `"Cleanup complete"` to the `*log` slice, ensuring it runs whether `action` succeeds or fails.
3. Run the unit tests:
   ```bash
   go test -v
   ```
