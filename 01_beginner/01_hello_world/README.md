# Module 01: Hello World 👋

Welcome to your first Go program! In this exercise, you'll learn the structure of a basic Go program, package declaration, importing packages, and functions.

## Concepts

### 1. Package Declaration
Every Go file must start with a `package` declaration. The `main` package tells the Go compiler that this file should be compiled as an executable program rather than a library.
```go
package main
```

### 2. Imports
To use code from other packages, we use the `import` statement. The standard library package `fmt` provides formatting and printing functions.
```go
import "fmt"
```

### 3. The Main Function
The `main()` function is the entry point of every Go executable program. It takes no arguments and returns nothing.
```go
func main() {
    fmt.Println("Hello, World!")
}
```

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/01_beginner/01_hello_world/exercise.go).
2. Inside `Greeting()`, replace the `TODO` to return the string `"Hello, World!"`.
3. Run the unit tests to verify your solution:
   ```bash
   go test -v
   ```
