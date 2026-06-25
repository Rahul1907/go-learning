package main

import "math"

// Shape interface defines shapes behavior.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle is a rectangular shape.
type Rectangle struct {
	Width, Height float64
}

// Area calculates Rectangle area.
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Perimeter calculates Rectangle perimeter.
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Circle is a circular shape.
type Circle struct {
	Radius float64
}

// Area calculates Circle area.
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// Perimeter calculates Circle perimeter.
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// GetDetails returns shape area and perimeter.
func GetDetails(s Shape) (area, perimeter float64) {
	return s.Area(), s.Perimeter()
}
