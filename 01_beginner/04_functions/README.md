# Module 04: Functions 🧩

Functions in Go are first-class citizens. They can take parameters, return multiple values, and can even be assigned to variables.

## Concepts

### 1. Basic Functions
```go
func Add(a int, b int) int {
    return a + b
}
```
If consecutive parameters share the same type, you can omit the type for all but the last one:
```go
func Add(a, b int) int {
    return a + b
}
```

### 2. Multiple Return Values
Go functions can return multiple values. This is widely used for returning both a result and an `error`.
```go
func Swap(x, y string) (string, string) {
    return y, x
}
```

### 3. Named & Naked Returns
Go allows naming the return variables in the function signature. They are initialized to their zero values. If you do this, a plain `return` statement (without arguments) returns the current values of the named return variables. This is called a "naked return".
```go
func Split(sum int) (x, y int) {
    x = sum * 4 / 9
    y = sum - x
    return // Returns x and y automatically
}
```
*Note: Naked returns should only be used in very short functions to avoid hurting readability.*

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/01_beginner/04_functions/exercise.go).
2. Complete the tasks marked with `TODO`:
   - Implement `Divide(dividend, divisor float64) (float64, error)`. If `divisor == 0`, import `"errors"` and return `0, errors.New("cannot divide by zero")`. Otherwise, return the division result and `nil` for the error.
   - Implement `SplitName(fullName string) (firstName, lastName string)` using **named return values**. (Tip: use standard library's `strings.SplitN(fullName, " ", 2)` or `strings.Index`). If no space is found, the `firstName` should be the `fullName`, and `lastName` should be empty.
3. Run the unit tests:
   ```bash
   go test -v
   ```
