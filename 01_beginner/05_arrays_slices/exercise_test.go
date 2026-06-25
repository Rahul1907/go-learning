package main

import (
	"reflect"
	"testing"
)

func TestSumArray(t *testing.T) {
	arr := [5]int{1, 2, 3, 4, 5}
	got := SumArray(arr)
	want := 15
	if got != want {
		t.Errorf("SumArray(%v) = %d; want %d", arr, got, want)
	}
}

func TestFilterEven(t *testing.T) {
	tests := []struct {
		input []int
		want  []int
	}{
		{[]int{1, 2, 3, 4, 5, 6}, []int{2, 4, 6}},
		{[]int{1, 3, 5}, []int{}},
		{[]int{2, 4, 8}, []int{2, 4, 8}},
		{[]int{}, []int{}},
		{nil, nil},
	}

	for _, tt := range tests {
		got := FilterEven(tt.input)
		// Treat nil and empty slice identically for testing, but let's allow either
		if len(got) == 0 && len(tt.want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("FilterEven(%v) = %v; want %v", tt.input, got, tt.want)
		}
	}
}

func TestReverseSlice(t *testing.T) {
	tests := []struct {
		input []int
		want  []int
	}{
		{[]int{1, 2, 3}, []int{3, 2, 1}},
		{[]int{42}, []int{42}},
		{[]int{}, []int{}},
		{nil, nil},
	}

	for _, tt := range tests {
		original := make([]int, len(tt.input))
		copy(original, tt.input)

		got := ReverseSlice(tt.input)

		if len(got) == 0 && len(tt.want) == 0 {
			continue
		}

		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("ReverseSlice(%v) = %v; want %v", tt.input, got, tt.want)
		}

		// Ensure original slice was not modified
		if !reflect.DeepEqual(tt.input, original) {
			t.Errorf("ReverseSlice modified the input slice! Got input %v; original %v", tt.input, original)
		}
	}
}
