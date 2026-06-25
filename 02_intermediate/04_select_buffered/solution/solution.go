package main

import (
	"errors"
	"time"
)

// FetchDataWithTimeout attempts to read from dataChan.
func FetchDataWithTimeout(dataChan chan string, timeout time.Duration) (string, error) {
	select {
	case data := <-dataChan:
		return data, nil
	case <-time.After(timeout):
		return "", errors.New("timeout")
	}
}

// NonBlockingSend attempts to send val to ch.
func NonBlockingSend(ch chan int, val int) bool {
	select {
	case ch <- val:
		return true
	default:
		return false
	}
}
