package main

// Map transforms a slice of type T into a slice of type U by applying the mapper function f to each element.
func Map[T any, U any](slice []T, f func(T) U) []U {
	// TODO: Implement Map
	return nil
}

// Stack is a generic LIFO (Last In, First Out) stack data structure.
type Stack[T any] struct {
	// TODO: Add slice field of type T to hold elements
}

// Push adds an element to the top of the stack.
func (s *Stack[T]) Push(val T) {
	// TODO: Implement Push
}

// Pop removes and returns the top element of the stack.
// If the stack is empty, it returns the zero value of type T and false.
// Otherwise, it returns the popped value and true.
func (s *Stack[T]) Pop() (T, bool) {
	// TODO: Implement Pop (Tip: Use "var zero T" to get the zero value of T)
	var zero T
	return zero, false
}

// Size returns the number of elements in the stack.
func (s *Stack[T]) Size() int {
	// TODO: Implement Size
	return 0
}
