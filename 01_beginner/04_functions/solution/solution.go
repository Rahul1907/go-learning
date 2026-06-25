package main

import (
	"errors"
	"strings"
)

// Divide performs floating-point division.
func Divide(dividend, divisor float64) (float64, error) {
	if divisor == 0 {
		return 0.0, errors.New("cannot divide by zero")
	}
	return dividend / divisor, nil
}

// SplitName splits a full name into a first name and a last name.
func SplitName(fullName string) (firstName, lastName string) {
	parts := strings.SplitN(fullName, " ", 2)
	if len(parts) >= 1 {
		firstName = parts[0]
	}
	if len(parts) >= 2 {
		lastName = parts[1]
	}
	return
}
