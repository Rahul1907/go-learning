# Module 03: Control Flow 🧭

Control flow allows your program to make decisions and execute code repeatedly. In Go, there are fewer keywords to learn (e.g., there is no `while` loop, only `for`).

## Concepts

### 1. If / Else
In Go, conditions do not require parentheses `()`, but curly braces `{}` are mandatory.
```go
if x > 10 {
    fmt.Println("Big")
} else if x > 5 {
    fmt.Println("Medium")
} else {
    fmt.Println("Small")
}
```

### 2. For Loops (Go's Only Loop)
Go uses `for` for all looping structures.

- **Classic Three-Component Loop**:
  ```go
  for i := 0; i < 10; i++ {
      fmt.Println(i)
  }
  ```
- **"While" Loop Equivalent** (omit init and post statements):
  ```go
  sum := 1
  for sum < 1000 {
      sum += sum
  }
  ```
- **Infinite Loop**:
  ```go
  for {
      // Break out using 'break' or return from the function
      break
  }
  ```

### 3. Switch
Go's `switch` is cleaner than in C/C++/Java because it executes only the selected case. A `break` statement is provided automatically at the end of each case. If you want fallthrough behavior, you must use the `fallthrough` keyword.
```go
switch day {
case "Saturday", "Sunday":
    fmt.Println("Weekend")
default:
    fmt.Println("Weekday")
}
```

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/01_beginner/03_control_flow/exercise.go).
2. Complete the tasks marked with `TODO`:
   - Implement `FizzBuzz(n int) string`. (Tip: use `strconv.Itoa(n)` to convert an integer to a string).
   - Implement `SumUpTo(n int) int` using a loop to sum all numbers from 1 to `n` inclusive.
   - Implement `GetDayType(day string) string` using a `switch` statement to return `"Weekend"`, `"Weekday"`, or `"Invalid"`.
3. Run the unit tests:
   ```bash
   go test -v
   ```
