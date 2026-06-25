package main

import (
	"testing"
)

func TestDivide(t *testing.T) {
	// Success case
	val, err := Divide(10.0, 2.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 5.0 {
		t.Errorf("Divide(10, 2) = %v; want 5.0", val)
	}

	// Error case
	_, err = Divide(10.0, 0.0)
	if err == nil {
		t.Fatal("expected error but got nil")
	}
	if err.Error() != "cannot divide by zero" {
		t.Errorf("error message = %q; want \"cannot divide by zero\"", err.Error())
	}
}

func TestSplitName(t *testing.T) {
	tests := []struct {
		fullName  string
		wantFirst string
		wantLast  string
	}{
		{"John Doe", "John", "Doe"},
		{"Ada Lovelace", "Ada", "Lovelace"},
		{"SingleName", "SingleName", ""},
		{"Three Part Name", "Three", "Part Name"},
		{"", "", ""},
	}

	for _, tt := range tests {
		first, last := SplitName(tt.fullName)
		if first != tt.wantFirst || last != tt.wantLast {
			t.Errorf("SplitName(%q) = (%q, %q); want (%q, %q)",
				tt.fullName, first, last, tt.wantFirst, tt.wantLast)
		}
	}
}
