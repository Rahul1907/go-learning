package main

import "testing"

func TestGreeting(t *testing.T) {
	expected := "Hello, World!"
	actual := Greeting()
	if actual != expected {
		t.Errorf("Greeting() = %q; want %q", actual, expected)
	}
}
