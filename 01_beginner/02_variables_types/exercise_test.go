package main

import (
	"math"
	"testing"
)

func TestCelsiusToFahrenheit(t *testing.T) {
	tests := []struct {
		celsius float64
		want    float64
	}{
		{0.0, 32.0},
		{100.0, 212.0},
		{-40.0, -40.0},
		{37.0, 98.6},
	}

	for _, tt := range tests {
		got := CelsiusToFahrenheit(tt.celsius)
		if math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("CelsiusToFahrenheit(%v) = %v; want %v", tt.celsius, got, tt.want)
		}
	}
}

func TestCalculateCircleArea(t *testing.T) {
	got := CalculateCircleArea(10.0)
	want := 314.159 // 3.14159 * 10 * 10
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("CalculateCircleArea(10.0) = %v; want %v", got, want)
	}
}

func TestIntToFloatAndMultiply(t *testing.T) {
	got := IntToFloatAndMultiply(5, 2.5)
	want := 12.5
	if got != want {
		t.Errorf("IntToFloatAndMultiply(5, 2.5) = %v; want %v", got, want)
	}
}
