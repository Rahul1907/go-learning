# Module 16: Generics 🧬

Since Go 1.18, you can write generic code using type parameters. Generics allow you to write algorithms and data structures that work on any type while retaining full compile-time type safety.

## Concepts

### 1. Generic Functions
To make a function generic, specify type parameters in square brackets `[T any]` before the function parameter list:
```go
func PrintSlice[T any](s []T) {
    for _, v := range s {
        fmt.Println(v)
    }
}
```
Here, `T` is a type parameter, and `any` is a constraint (alias for `interface{}`).

### 2. Constraints
Constraints restrict the set of types that can be passed to a type parameter.
- **`any`**: Allows any type.
- **`comparable`**: Built-in constraint that allows any type supporting the `==` and `!=` operators.
- **Custom Union Constraints**:
  ```go
  type Numeric interface {
      int | int64 | float64
  }
  
  func Min[T Numeric](a, b T) T {
      if a < b {
          return a
      }
      return b
  }
  ```

### 3. Generic Types
You can also define generic structs, maps, or interfaces:
```go
type Set[T comparable] struct {
    elements map[T]struct{}
}
```

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/03_advanced/03_generics/exercise.go).
2. Complete the tasks marked with `TODO`:
   - Implement `Map[T any, U any](slice []T, f func(T) U) []U`. This is a classic map function that transforms a slice of type `T` into a slice of type `U` using the mapping function `f`.
   - Implement `Stack[T any]`, a generic LIFO (Last In, First Out) stack struct. Implement methods:
     - `Push(val T)`: Appends an element to the stack.
     - `Pop() (T, bool)`: Removes the top element from the stack and returns it. If the stack is empty, return the zero value of `T` and `false`.
     - `Size() int`: Returns the current size of the stack.
3. Run the unit tests:
   ```bash
   go test -v
   ```
