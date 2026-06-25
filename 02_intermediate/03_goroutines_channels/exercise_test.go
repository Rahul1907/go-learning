package main

import (
	"testing"
	"time"
)

func TestSquareConcurrent(t *testing.T) {
	ch := make(chan int)
	go SquareConcurrent(5, ch)

	select {
	case got := <-ch:
		if got != 25 {
			t.Errorf("SquareConcurrent(5) sent %d; want 25", got)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Timeout waiting for SquareConcurrent result")
	}
}

func TestGenerateSequence(t *testing.T) {
	ch := GenerateSequence(5)

	var got []int
	timeout := time.After(1 * time.Second)

	for {
		select {
		case val, ok := <-ch:
			if !ok {
				// Success: channel closed
				goto done
			}
			got = append(got, val)
		case <-timeout:
			t.Fatal("Timeout waiting for sequence to finish or close")
		}
	}

done:
	want := []int{1, 2, 3, 4, 5}
	if len(got) != len(want) {
		t.Fatalf("sequence length = %d; want %d (values: %v)", len(got), len(want), got)
	}
	for i, v := range got {
		if v != want[i] {
			t.Errorf("sequence[%d] = %d; want %d", i, v, want[i])
		}
	}
}
