# Module 11: Buffered Channels & Select 🚦

By default, channels are unbuffered and block on send/receive until the other side is ready. This module introduces **Buffered Channels** (which store values up to a capacity without blocking) and the **Select** statement (which allows a goroutine to wait on multiple channel operations).

## Concepts

### 1. Buffered Channels
Buffered channels accept a limited number of values without a corresponding receiver for those values. You specify the buffer capacity as the second argument to `make`:
```go
ch := make(chan string, 2)
ch <- "first"  // Doesn't block
ch <- "second" // Doesn't block
// ch <- "third"  // Blocks because buffer is full (capacity 2)
```

### 2. The Select Statement
The `select` statement lets a goroutine wait on multiple communication operations. It blocks until one of its cases can proceed:
```go
select {
case msg1 := <-chan1:
    fmt.Println("Received:", msg1)
case chan2 <- 42:
    fmt.Println("Sent 42 to chan2")
}
```
If multiple cases are ready, Go picks one at random.

### 3. Timeouts with Select
A common pattern in Go is using `select` and `time.After` to implement timeouts:
```go
select {
case res := <-resultChan:
    fmt.Println("Result:", res)
case <-time.After(1 * time.Second):
    fmt.Println("Timeout!")
}
```

### 4. Non-Blocking Channel Operations
A `default` case in a `select` statement is run if none of the channel cases are ready. This allows non-blocking sends and receives:
```go
select {
case msg := <-ch:
    fmt.Println("Received", msg)
default:
    fmt.Println("No message received")
}
```

---

## Your Task

1. Open [exercise.go](file:///c:/temp/go-learning/02_intermediate/04_select_buffered/exercise.go).
2. Complete the tasks marked with `TODO`:
   - Implement `FetchDataWithTimeout(dataChan chan string, timeout time.Duration) (string, error)` using `select`. Wait for a message from `dataChan` or a timeout from `time.After(timeout)`. If timed out, return an error with the message `"timeout"`.
   - Implement `NonBlockingSend(ch chan int, val int) bool` which attempts to send `val` to `ch`. Use `select` with a `default` case to ensure the send never blocks. Return `true` if the send succeeded, and `false` if it would have blocked (i.e. the channel was full or has no receiver).
3. Run the unit tests:
   ```bash
   go test -v
   ```
