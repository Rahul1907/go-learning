package main

// Add returns the sum of two integers.
func Add(a, b int) int {
	return a + b
}

// Fibonacci returns the n-th Fibonacci number.
func Fibonacci(n int) int {
	if n <= 0 {
		return 0
	}
	if n == 1 {
		return 1
	}
	return Fibonacci(n-1) + Fibonacci(n-2)
}
