package main

// Map transforms a slice of type T into a slice of type U by applying the mapper function f to each element.
func Map[T any, U any](slice []T, f func(T) U) []U {
	if slice == nil {
		return nil
	}
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = f(v)
	}
	return result
}

// Stack is a generic LIFO (Last In, First Out) stack data structure.
type Stack[T any] struct {
	elements []T
}

// Push adds an element to the top of the stack.
func (s *Stack[T]) Push(val T) {
	s.elements = append(s.elements, val)
}

// Pop removes and returns the top element of the stack.
func (s *Stack[T]) Pop() (T, bool) {
	n := len(s.elements)
	if n == 0 {
		var zero T
		return zero, false
	}
	val := s.elements[n-1]
	s.elements = s.elements[:n-1]
	return val, true
}

// Size returns the number of elements in the stack.
func (s *Stack[T]) Size() int {
	return len(s.elements)
}
