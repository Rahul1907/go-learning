# Module 05: Arrays & Slices 🍕

In Go, there is a distinct difference between fixed-size **Arrays** and dynamic-size **Slices**. Slices are built on top of arrays and are much more common in everyday Go code.

## Concepts

### 1. Arrays
Arrays have a fixed size that is part of their type. Once declared, you cannot resize them.
```go
var a [5]int // An array of 5 integers, initialized to 0
a[0] = 100
```

### 2. Slices
Slices do not have a fixed size. They are a dynamically sized, flexible view into the elements of an array.
```go
var s []int // A slice of integers (currently nil, size 0)
```
- **Creating a Slice using `make`**: Use `make` to initialize a slice with a specific length and capacity:
  ```go
  s := make([]int, 5) // Creates a slice of length 5, elements initialized to 0
  ```
- **Adding elements using `append`**: `append` returns a new slice containing the added elements:
  ```go
  s = append(s, 42)
  s = append(s, 10, 20)
  ```
- **Slicing syntax `s[low:high]`**: You can create a sub-slice:
  ```go
  sub := s[1:3] // Elements from index 1 to 2
  ```

### 3. Iterating with Range
You can iterate over an array or slice using the `range` keyword. It returns both the **index** and the **value** of each element.
```go
nums := []int{2, 4, 6}
for index, value := range nums {
    fmt.Printf("Index: %d, Value: %d\n", index, value)
}

// Ignore index using underscore:
for _, val := range nums {
    fmt.Println(val)
}
```

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/01_beginner/05_arrays_slices/exercise.go).
2. Complete the tasks marked with `TODO`:
   - Implement `SumArray(arr [5]int) int` to calculate the sum of the elements in a fixed-size array of 5 integers.
   - Implement `FilterEven(nums []int) []int` to return a new slice containing only the even numbers from the input slice.
   - Implement `ReverseSlice(nums []int) []int` to return a new slice with the elements of the input slice in reverse order.
3. Run the unit tests:
   ```bash
   go test -v
   ```
