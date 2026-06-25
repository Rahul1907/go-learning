package main

import (
	"errors"
	"testing"
	"time"
)

func TestFetchDataWithTimeout(t *testing.T) {
	// Case 1: success before timeout
	ch := make(chan string, 1)
	go func() {
		time.Sleep(10 * time.Millisecond)
		ch <- "hello"
	}()

	res, err := FetchDataWithTimeout(ch, 100*time.Millisecond)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res != "hello" {
		t.Errorf("got %q; want \"hello\"", res)
	}

	// Case 2: timeout
	ch2 := make(chan string) // no sender
	res, err = FetchDataWithTimeout(ch2, 10*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
	if err.Error() != "timeout" {
		t.Errorf("expected error \"timeout\", got: %v", err)
	}
	if res != "" {
		t.Errorf("expected empty string on timeout, got %q", res)
	}
}

func TestNonBlockingSend(t *testing.T) {
	// Case 1: send to buffered channel with space (should succeed)
	ch1 := make(chan int, 1)
	succeeded := NonBlockingSend(ch1, 42)
	if !succeeded {
		t.Error("expected send to buffered channel to succeed")
	}

	// Verify the value was actually sent
	val := <-ch1
	if val != 42 {
		t.Errorf("got %d; want 42", val)
	}

	// Case 2: send to full channel (should fail/return false immediately)
	ch2 := make(chan int, 1)
	ch2 <- 100 // fill it
	succeeded = NonBlockingSend(ch2, 200)
	if succeeded {
		t.Error("expected send to full channel to fail, but returned true")
	}

	// Case 3: send to unbuffered channel with no receiver (should fail/return false immediately)
	ch3 := make(chan int)
	succeeded = NonBlockingSend(ch3, 300)
	if succeeded {
		t.Error("expected send to unbuffered channel with no receiver to fail, but returned true")
	}
}
