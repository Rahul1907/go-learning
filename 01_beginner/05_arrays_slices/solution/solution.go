package main

// SumArray returns the sum of the elements in a fixed-size array of 5 integers.
func SumArray(arr [5]int) int {
	sum := 0
	for _, val := range arr {
		sum += val
	}
	return sum
}

// FilterEven returns a new slice containing only the even numbers from the input slice.
func FilterEven(nums []int) []int {
	if nums == nil {
		return nil
	}
	result := []int{}
	for _, val := range nums {
		if val%2 == 0 {
			result = append(result, val)
		}
	}
	return result
}

// ReverseSlice returns a new slice with elements of the input slice in reverse order.
func ReverseSlice(nums []int) []int {
	if nums == nil {
		return nil
	}
	n := len(nums)
	result := make([]int, n)
	for i, val := range nums {
		result[n-1-i] = val
	}
	return result
}
