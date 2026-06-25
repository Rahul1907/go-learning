# Module 10: Goroutines & Channels 🌀

Concurrency is built directly into the core of Go. It is designed around the communicating sequential processes (CSP) model using **Goroutines** and **Channels**.

## Concepts

### 1. Goroutines
A goroutine is a lightweight thread of execution managed by the Go runtime. You start a goroutine by prefixing a function call with the `go` keyword:
```go
go doWork() // Runs concurrently in the background
```

### 2. Channels
Channels are typed pipelines through which you can send and receive values with the channel operator, `<-`.
- **Create**:
  ```go
  ch := make(chan int) // Unbuffered channel of integers
  ```
- **Send**:
  ```go
  ch <- 42 // Send value 42 to channel ch
  ```
- **Receive**:
  ```go
  val := <-ch // Receive a value from ch and assign to val
  ```
*Sends and receives block by default until the other side is ready. This allows goroutines to synchronize without explicit locks.*

### 3. Closing Channels
A sender can `close` a channel to indicate that no more values will be sent. Receivers can check if a channel has been closed:
```go
val, ok := <-ch
if !ok {
    // Channel is closed and empty!
}
```
You can also use `range` to receive values from a channel until it is closed:
```go
for val := range ch {
    fmt.Println(val)
}
```
*Rule: Only the sender should close a channel, never the receiver. Sending to a closed channel will cause a panic.*

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/02_intermediate/03_goroutines_channels/exercise.go).
2. Complete the tasks marked with `TODO`:
   - Implement `SquareConcurrent(num int, resultChan chan int)` which calculates `num * num` and sends it to `resultChan`.
   - Implement `GenerateSequence(n int) chan int` which creates a channel, spawns a goroutine to send the numbers `1` to `n` inclusive into it, closes the channel when done, and returns the channel to the caller.
3. Run the unit tests:
   ```bash
   go test -v
   ```
