package main

import (
	"time"
)

// TODO: Import necessary packages (e.g. "errors")

// FetchDataWithTimeout attempts to read from dataChan.
// If it receives data before timeout duration elapses, it returns the data and nil.
// If the timeout elapses first, it returns an empty string and an error with the message "timeout".
func FetchDataWithTimeout(dataChan chan string, timeout time.Duration) (string, error) {
	// TODO: Implement FetchDataWithTimeout using select and time.After
	return "", nil
}

// NonBlockingSend attempts to send val to ch.
// If the channel is ready to receive, it sends the value and returns true.
// If the send would block (because channel is full/unbuffered with no receiver),
// it should enter the default case and return false immediately without blocking.
func NonBlockingSend(ch chan int, val int) bool {
	// TODO: Implement non-blocking send using select and default
	return false
}
