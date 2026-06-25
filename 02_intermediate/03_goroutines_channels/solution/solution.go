package main

// SquareConcurrent calculates num * num and sends the result to resultChan.
func SquareConcurrent(num int, resultChan chan int) {
	resultChan <- num * num
}

// GenerateSequence creates a channel, spawns a goroutine that sends numbers
// 1 to n (inclusive) to the channel, closes the channel, and returns it.
func GenerateSequence(n int) chan int {
	ch := make(chan int)

	go func() {
		for i := 1; i <= n; i++ {
			ch <- i
		}
		close(ch)
	}()

	return ch
}
