package main

import (
	"errors"
	"testing"
)

func TestValidateScore(t *testing.T) {
	// Valid cases
	if err := ValidateScore(0); err != nil {
		t.Errorf("ValidateScore(0) returned unexpected error: %v", err)
	}
	if err := ValidateScore(50); err != nil {
		t.Errorf("ValidateScore(50) returned unexpected error: %v", err)
	}
	if err := ValidateScore(100); err != nil {
		t.Errorf("ValidateScore(100) returned unexpected error: %v", err)
	}

	// Invalid case: too low
	err1 := ValidateScore(-5)
	if err1 == nil {
		t.Fatal("expected error for ValidateScore(-5), got nil")
	}
	var invalidScoreErr1 *ErrInvalidScore
	if !errors.As(err1, &invalidScoreErr1) {
		t.Errorf("expected error of type *ErrInvalidScore, got: %T", err1)
	} else if invalidScoreErr1.Score != -5 {
		t.Errorf("expected score in error to be -5, got %d", invalidScoreErr1.Score)
	}
	expectedMsg1 := "invalid score: -5, must be between 0 and 100"
	if err1.Error() != expectedMsg1 {
		t.Errorf("error message = %q; want %q", err1.Error(), expectedMsg1)
	}

	// Invalid case: too high
	err2 := ValidateScore(105)
	if err2 == nil {
		t.Fatal("expected error for ValidateScore(105), got nil")
	}
	var invalidScoreErr2 *ErrInvalidScore
	if !errors.As(err2, &invalidScoreErr2) {
		t.Errorf("expected error of type *ErrInvalidScore, got: %T", err2)
	} else if invalidScoreErr2.Score != 105 {
		t.Errorf("expected score in error to be 105, got %d", invalidScoreErr2.Score)
	}
	expectedMsg2 := "invalid score: 105, must be between 0 and 100"
	if err2.Error() != expectedMsg2 {
		t.Errorf("error message = %q; want %q", err2.Error(), expectedMsg2)
	}
}

func TestSafeExecute(t *testing.T) {
	var log []string

	// Case 1: action succeeds
	actionSuccess := func() error {
		log = append(log, "Action ran")
		return nil
	}
	err := SafeExecute(actionSuccess, &log)
	if err != nil {
		t.Errorf("SafeExecute returned unexpected error: %v", err)
	}
	if len(log) != 2 || log[0] != "Action ran" || log[1] != "Cleanup complete" {
		t.Errorf("unexpected log state after success: %v", log)
	}

	// Reset log
	log = []string{}

	// Case 2: action fails
	actionFailure := func() error {
		log = append(log, "Action failed")
		return errors.New("some error")
	}
	err = SafeExecute(actionFailure, &log)
	if err == nil {
		t.Fatal("expected error from SafeExecute, got nil")
	}
	if err.Error() != "some error" {
		t.Errorf("unexpected error message: %v", err)
	}
	if len(log) != 2 || log[0] != "Action failed" || log[1] != "Cleanup complete" {
		t.Errorf("unexpected log state after failure: %v", log)
	}
}
