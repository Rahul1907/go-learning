package main

import "testing"

func TestFizzBuzz(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{1, "1"},
		{3, "Fizz"},
		{5, "Buzz"},
		{15, "FizzBuzz"},
		{30, "FizzBuzz"},
		{9, "Fizz"},
		{10, "Buzz"},
	}

	for _, tt := range tests {
		got := FizzBuzz(tt.n)
		if got != tt.want {
			t.Errorf("FizzBuzz(%d) = %q; want %q", tt.n, got, tt.want)
		}
	}
}

func TestSumUpTo(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{0, 0},
		{1, 1},
		{5, 15},   // 1+2+3+4+5
		{10, 55}, // 1+2+...+10
	}

	for _, tt := range tests {
		got := SumUpTo(tt.n)
		if got != tt.want {
			t.Errorf("SumUpTo(%d) = %d; want %d", tt.n, got, tt.want)
		}
	}
}

func TestGetDayType(t *testing.T) {
	tests := []struct {
		day  string
		want string
	}{
		{"Monday", "Weekday"},
		{"Friday", "Weekday"},
		{"Saturday", "Weekend"},
		{"Sunday", "Weekend"},
		{"Funday", "Invalid"},
		{"", "Invalid"},
	}

	for _, tt := range tests {
		got := GetDayType(tt.day)
		if got != tt.want {
			t.Errorf("GetDayType(%q) = %q; want %q", tt.day, got, tt.want)
		}
	}
}
