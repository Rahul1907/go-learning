# Module 13: Go Modules & Packages 📦

Go programs are organized into packages. A package is a collection of source files in the same directory that are compiled together. Go Modules manage dependencies and define the import paths for your packages.

## Concepts

### 1. Visibility (Exported vs. Unexported)
Go does not have access modifiers like `public`, `private`, or `protected`. Instead, visibility is determined by the **casing of the first letter** of the identifier (variable, function, struct, field):
- **Exported (Public)**: Starts with a capital letter (e.g., `Add`, `User`, `User.Email`). Visible outside the package.
- **Unexported (Private)**: Starts with a lowercase letter (e.g., `subtract`, `secretToken`). Only visible inside the package.

### 2. Creating and Importing Local Packages
Given our root `go.mod` declares the module name as `go-learning`:
```go
module go-learning
```
If we create a subdirectory `calculator/` with a file `calc.go` having `package calculator`, we can import it in another package like this:
```go
import "go-learning/02_intermediate/06_modules_packages/calculator"
```

---

## Your Task

1. Read [exercise.go](file:///c:/temp/go-learning/02_intermediate/06_modules_packages/exercise.go).
2. Create a folder named `mathutils` inside `02_intermediate/06_modules_packages/`.
3. Create a file named [mathutils.go](file:///c:/temp/go-learning/02_intermediate/06_modules_packages/mathutils/mathutils.go) inside that folder with:
   - `package mathutils`
   - An exported function `Add(a, b int) int`
   - An unexported function `subtract(a, b int) int`
   - An exported struct `Config` with:
     - An exported field `AppName string`
     - An unexported field `apiKey string`
4. Complete the code in [exercise.go](file:///c:/temp/go-learning/02_intermediate/06_modules_packages/exercise.go) by:
   - Importing the local `mathutils` package: `"go-learning/02_intermediate/06_modules_packages/mathutils"`
   - Completing `RunCalculationAndConfig` to return the sum using `mathutils.Add` and the app name using `mathutils.Config`.
5. Run the unit tests:
   ```bash
   go test -v
   ```
