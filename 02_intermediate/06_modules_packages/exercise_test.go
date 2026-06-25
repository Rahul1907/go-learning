package main

import (
	"testing"
)

func TestRunCalculationAndConfig(t *testing.T) {
	sum, name := RunCalculationAndConfig(10, 20, "GoLearning")
	if sum != 30 {
		t.Errorf("sum = %d; want 30", sum)
	}
	if name != "GoLearning" {
		t.Errorf("name = %q; want %q", name, "GoLearning")
	}
}
