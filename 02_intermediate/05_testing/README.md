# Module 12: Testing in Go 🧪

Go has a built-in testing framework provided by the `testing` package and the `go test` command. Go promotes simple, programmatic test writing instead of heavy DSLs or assertion frameworks.

## Concepts

### 1. Test Files and Function Signatures
- **File naming**: Test files must end with `_test.go`.
- **Function naming**: Test functions must begin with `Test` (capital T) and take a pointer to `testing.T`:
  ```go
  func TestAdd(t *testing.T) { ... }
  ```
- **Failing a Test**: Call `t.Errorf` or `t.Fatalf` to report failure:
  ```go
  if got != want {
      t.Errorf("got %d; want %d", got, want)
  }
  ```

### 2. Table-Driven Tests
The standard idiom for testing multiple inputs in Go is using table-driven tests. You define a slice of anonymous structs containing input arguments and expected output, then iterate over it:
```go
func TestMultiply(t *testing.T) {
    tests := []struct {
        a, b int
        want int
    }{
        {2, 3, 6},
        {0, 5, 0},
        {-2, -3, 6},
    }

    for _, tt := range tests {
        got := Multiply(tt.a, tt.b)
        if got != tt.want {
            t.Errorf("Multiply(%d, %d) = %d; want %d", tt.a, tt.b, got, tt.want)
        }
    }
}
```

### 3. Benchmarks
You can write benchmark functions to measure the performance of your code. They start with `Benchmark` and take a pointer to `testing.B`. The benchmark function must run the target code in a loop `b.N` times:
```go
func BenchmarkMultiply(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Multiply(2, 3)
    }
}
```
Run benchmarks using:
```bash
go test -bench=.
```

---

## Your Task

For this exercise, the code is already written in [math_utils.go](file:///c:/temp/go-learning/02_intermediate/05_testing/math_utils.go). Your job is to write the tests!

1. Open [exercise_test.go](file:///c:/temp/go-learning/02_intermediate/05_testing/exercise_test.go).
2. Complete the tasks marked with `TODO`:
   - Write a unit test `TestAdd` for `Add(a, b int)`.
   - Write a **table-driven test** `TestFibonacci` for `Fibonacci(n int)` testing at least 5 different inputs (e.g., 0, 1, 2, 5, 10).
   - Write a benchmark function `BenchmarkFibonacci10` to measure `Fibonacci(10)`.
3. Run the unit tests:
   ```bash
   go test -v
   ```
4. Run the benchmark:
   ```bash
   go test -bench=.
   ```
