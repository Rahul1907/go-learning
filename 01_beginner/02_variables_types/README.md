# Module 02: Variables & Basic Types 📦

In Go, variables are explicitly typed, and the type system is strictly enforced. There is no implicit type conversion (casting) in Go.

## Concepts

### 1. Declaring Variables
There are two primary ways to declare variables:

- **Using `var`** (often used for package-level variables or when initializing a variable without a starting value):
  ```go
  var name string = "Go"
  var age int // Initialized to default zero value: 0
  ```
- **Short declaration `:=`** (only inside functions):
  ```go
  country := "Japan" // Go infers the type as string
  ```

### 2. Constants
Constants are declared using the `const` keyword. Their values must be known at compile time.
```go
const Pi = 3.14159
```

### 3. Basic Types
- Integers: `int`, `int8`, `int16`, `int32`, `int64`, `uint`, etc.
- Floats: `float32`, `float64`
- Booleans: `bool` (`true` or `false`)
- Strings: `string`

### 4. Type Conversions
Go requires explicit type conversions. You cannot perform operations on different types directly:
```go
var x int = 42
var y float64 = 1.5
// var result = x * y // Error: invalid operation (mismatched types int and float64)
var result = float64(x) * y // Correct!
```

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/01_beginner/02_variables_types/exercise.go).
2. Complete the tasks marked with `TODO`:
   - Define a constant `Pi` equal to `3.14159` at package level.
   - Implement `CelsiusToFahrenheit(c float64) float64` (Formula: `(C * 9/5) + 32`).
   - Implement `CalculateCircleArea(radius float64) float64` using your `Pi` constant (Formula: `Pi * radius^2`).
   - Implement `IntToFloatAndMultiply(x int, y float64) float64` by casting `x` to `float64` and multiplying it by `y`.
3. Run the unit tests to verify:
   ```bash
   go test -v
   ```
