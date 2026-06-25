package main

// SquareConcurrent calculates num * num and sends the result to resultChan.
func SquareConcurrent(num int, resultChan chan int) {
	// TODO: Calculate square and send to resultChan
}

// GenerateSequence creates a channel, spawns a goroutine that sends numbers
// 1 to n (inclusive) to the channel, closes the channel, and returns it.
func GenerateSequence(n int) chan int {
	ch := make(chan int)

	// TODO: Spawn a goroutine using `go` keyword
	// Inside the goroutine:
	// 1. Loop from 1 to n
	// 2. Send the number to ch
	// 3. Close ch when done

	return ch
}
