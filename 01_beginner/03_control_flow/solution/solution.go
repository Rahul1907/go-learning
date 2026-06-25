package main

import "strconv"

// FizzBuzz returns "Fizz" if n is divisible by 3, "Buzz" if n is divisible by 5,
// "FizzBuzz" if divisible by both 3 and 5, or the number as a string otherwise.
func FizzBuzz(n int) string {
	if n%3 == 0 && n%5 == 0 {
		return "FizzBuzz"
	}
	if n%3 == 0 {
		return "Fizz"
	}
	if n%5 == 0 {
		return "Buzz"
	}
	return strconv.Itoa(n)
}

// SumUpTo calculates the sum of all integers from 1 to n.
func SumUpTo(n int) int {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}
	return sum
}

// GetDayType takes a weekday name string and returns:
// - "Weekend" for "Saturday" or "Sunday"
// - "Weekday" for "Monday", "Tuesday", "Wednesday", "Thursday", "Friday"
// - "Invalid" for any other string
func GetDayType(day string) string {
	switch day {
	case "Saturday", "Sunday":
		return "Weekend"
	case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
		return "Weekday"
	default:
		return "Invalid"
	}
}
