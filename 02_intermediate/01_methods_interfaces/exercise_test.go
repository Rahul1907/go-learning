package main

import (
	"math"
	"testing"
)

func TestRectangle(t *testing.T) {
	var _ Shape = Rectangle{} // Compile-time check: Rectangle implements Shape

	r := Rectangle{Width: 10, Height: 5}

	if r.Area() != 50.0 {
		t.Errorf("Rectangle.Area() = %v; want 50.0", r.Area())
	}

	if r.Perimeter() != 30.0 {
		t.Errorf("Rectangle.Perimeter() = %v; want 30.0", r.Perimeter())
	}
}

func TestCircle(t *testing.T) {
	var _ Shape = Circle{} // Compile-time check: Circle implements Shape

	c := Circle{Radius: 3}

	wantArea := math.Pi * 9
	if math.Abs(c.Area()-wantArea) > 1e-9 {
		t.Errorf("Circle.Area() = %v; want %v", c.Area(), wantArea)
	}

	wantPerimeter := 2 * math.Pi * 3
	if math.Abs(c.Perimeter()-wantPerimeter) > 1e-9 {
		t.Errorf("Circle.Perimeter() = %v; want %v", c.Perimeter(), wantPerimeter)
	}
}

func TestGetDetails(t *testing.T) {
	r := Rectangle{Width: 4, Height: 3}
	area, perimeter := GetDetails(r)
	if area != 12.0 || perimeter != 14.0 {
		t.Errorf("GetDetails(Rectangle) = (%v, %v); want (12.0, 14.0)", area, perimeter)
	}
}
