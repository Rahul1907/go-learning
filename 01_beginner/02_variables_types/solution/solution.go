package main

const Pi = 3.14159

// CelsiusToFahrenheit converts Celsius temperature to Fahrenheit.
func CelsiusToFahrenheit(c float64) float64 {
	return (c * 9.0 / 5.0) + 32.0
}

// CalculateCircleArea calculates the area of a circle given its radius.
func CalculateCircleArea(radius float64) float64 {
	return Pi * radius * radius
}

// IntToFloatAndMultiply casts the int x to a float64 and multiplies it by y.
func IntToFloatAndMultiply(x int, y float64) float64 {
	return float64(x) * y
}
