package main

import (
	"reflect"
	"testing"
)

func TestCountWords(t *testing.T) {
	text := "the quick brown fox jumps over the lazy dog"
	got := CountWords(text)
	want := map[string]int{
		"the": 2, "quick": 1, "brown": 1, "fox": 1,
		"jumps": 1, "over": 1, "lazy": 1, "dog": 1,
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("CountWords(%q) = %v; want %v", text, got, want)
	}

	empty := CountWords("")
	if len(empty) != 0 {
		t.Errorf("CountWords(\"\") = %v; want empty map", empty)
	}
}

func TestMergeMaps(t *testing.T) {
	m1 := map[string]int{"a": 1, "b": 2}
	m2 := map[string]int{"b": 3, "c": 4}

	got := MergeMaps(m1, m2)
	want := map[string]int{"a": 1, "b": 5, "c": 4}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("MergeMaps(%v, %v) = %v; want %v", m1, m2, got, want)
	}

	// Ensure inputs were not modified
	if m1["b"] != 2 || m2["b"] != 3 {
		t.Errorf("MergeMaps modified the input maps!")
	}
}

func TestHasKey(t *testing.T) {
	m := map[string]string{
		"name": "Alice",
		"city": "",
	}

	if !HasKey(m, "name") {
		t.Error("HasKey(m, \"name\") should be true")
	}

	// Important: empty string value should still return true because the key is present
	if !HasKey(m, "city") {
		t.Error("HasKey(m, \"city\") should be true (even if the value is empty)")
	}

	if HasKey(m, "age") {
		t.Error("HasKey(m, \"age\") should be false")
	}
}
