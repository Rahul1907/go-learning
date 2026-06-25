package main

// TODO: Import necessary packages (e.g., "fmt")

// TODO: Define the ErrInvalidScore custom error struct with a Score (int) field.
// TODO: Implement the Error() string method for ErrInvalidScore.

// ValidateScore checks if a score is between 0 and 100 inclusive.
// If valid, it returns nil. Otherwise, it returns a pointer to an ErrInvalidScore error.
func ValidateScore(score int) error {
	// TODO: Implement ValidateScore
	return nil
}

// SafeExecute executes the given action. It returns the error from action (if any).
// It must use a defer statement to append "Cleanup complete" to the log slice,
// ensuring the cleanup log is added regardless of whether action() succeeded or failed.
func SafeExecute(action func() error, log *[]string) error {
	// TODO: Use defer to append "Cleanup complete" to *log.
	// TODO: Execute the action, capture and return its error.
	return nil
}
