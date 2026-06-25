# Module 08: Methods & Interfaces 🧩

Go does not have classes, but you can define **methods** on types. Go's **interfaces** are implemented implicitly (structural typing), meaning a type satisfies an interface by implementing its methods, without using an explicit `implements` keyword.

## Concepts

### 1. Methods
A method is a function with a special **receiver** argument. The receiver appears in its own parameter list between the `func` keyword and the method name.

There are two types of receivers:
- **Value Receivers**: Operate on a copy of the value.
- **Pointer Receivers**: Operate on the actual value (allowing mutation, and avoiding copies of large structs).

```go
type Rect struct {
    Width, Height float64
}

// Value receiver
func (r Rect) Area() float64 {
    return r.Width * r.Height
}

// Pointer receiver (to scale the rectangle)
func (r *Rect) Scale(f float64) {
    r.Width *= f
    r.Height *= f
}
```

### 2. Interfaces
An interface type is defined as a set of method signatures.
```go
type Shape interface {
    Area() float64
}
```
A type implements an interface by implementing its methods. There is no explicit declaration of intent:
```go
// Rect automatically implements Shape because it has an Area() method with the correct signature.
var s Shape = Rect{Width: 10, Height: 5}
fmt.Println(s.Area()) // Prints 50
```

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/02_intermediate/01_methods_interfaces/exercise.go).
2. Complete the tasks marked with `TODO`:
   - Define a `Shape` interface with two methods: `Area() float64` and `Perimeter() float64`.
   - Define a `Rectangle` struct with `Width` and `Height` (both `float64`). Implement the `Shape` interface for it.
   - Define a `Circle` struct with `Radius` (`float64`). Implement the `Shape` interface for it (use `math.Pi`).
   - Implement `GetDetails(s Shape) (float64, float64)` to return the shape's Area and Perimeter.
3. Run the unit tests:
   ```bash
   go test -v
   ```
