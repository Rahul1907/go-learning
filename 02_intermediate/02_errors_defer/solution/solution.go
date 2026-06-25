package main

import "fmt"

// ErrInvalidScore is a custom error for invalid score boundaries.
type ErrInvalidScore struct {
	Score int
}

// Error implements the error interface.
func (e *ErrInvalidScore) Error() string {
	return fmt.Sprintf("invalid score: %d, must be between 0 and 100", e.Score)
}

// ValidateScore checks if score is valid.
func ValidateScore(score int) error {
	if score < 0 || score > 100 {
		return &ErrInvalidScore{Score: score}
	}
	return nil
}

// SafeExecute runs action and ensures cleanup log entry.
func SafeExecute(action func() error, log *[]string) error {
	defer func() {
		*log = append(*log, "Cleanup complete")
	}()
	return action()
}
