package main

import (
	"reflect"
	"strconv"
	"testing"
)

func TestMap(t *testing.T) {
	// Case 1: ints to strings
	ints := []int{1, 2, 3}
	strMapper := func(x int) string { return strconv.Itoa(x * 10) }
	gotStrs := Map(ints, strMapper)
	wantStrs := []string{"10", "20", "30"}
	if !reflect.DeepEqual(gotStrs, wantStrs) {
		t.Errorf("Map(ints) = %v; want %v", gotStrs, wantStrs)
	}

	// Case 2: strings to lengths
	strs := []string{"hello", "world", "go"}
	lenMapper := func(x string) int { return len(x) }
	gotLens := Map(strs, lenMapper)
	wantLens := []int{5, 5, 2}
	if !reflect.DeepEqual(gotLens, wantLens) {
		t.Errorf("Map(strs) = %v; want %v", gotLens, wantLens)
	}
}

func TestStack(t *testing.T) {
	t.Run("int stack", func(t *testing.T) {
		s := &Stack[int]{}
		if s.Size() != 0 {
			t.Errorf("initial size = %d; want 0", s.Size())
		}

		// Pop on empty
		val, ok := s.Pop()
		if ok || val != 0 {
			t.Errorf("Pop empty got (%v, %v); want (0, false)", val, ok)
		}

		s.Push(10)
		s.Push(20)
		if s.Size() != 2 {
			t.Errorf("size after pushes = %d; want 2", s.Size())
		}

		val, ok = s.Pop()
		if !ok || val != 20 {
			t.Errorf("Pop got (%v, %v); want (20, true)", val, ok)
		}
		if s.Size() != 1 {
			t.Errorf("size after pop = %d; want 1", s.Size())
		}

		val, ok = s.Pop()
		if !ok || val != 10 {
			t.Errorf("Pop got (%v, %v); want (10, true)", val, ok)
		}
		if s.Size() != 0 {
			t.Errorf("size after empty pop = %d; want 0", s.Size())
		}
	})

	t.Run("string stack", func(t *testing.T) {
		s := &Stack[string]{}
		s.Push("apple")
		s.Push("banana")

		val, ok := s.Pop()
		if !ok || val != "banana" {
			t.Errorf("Pop got (%q, %v); want (\"banana\", true)", val, ok)
		}
	})
}
