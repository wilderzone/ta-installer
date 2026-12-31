package main

import (
	"errors"
	"fmt"
)

// userErrorf builds a UserError with a formatted, user-facing message that wraps
// the given cause (which may be nil).
func userErrorf(cause error, format string, a ...any) *UserError {
	return &UserError{Message: fmt.Sprintf(format, a...), Cause: cause}
}

// userErrorOr returns the cause unchanged if it already carries a user-facing
// message, and otherwise wraps it in a UserError with the given fallback message.
// Use this where a caller adds context to an error that a deeper layer may
// already have described better, so the more specific message is not masked.
func userErrorOr(cause error, format string, a ...any) error {
	var userError *UserError
	if errors.As(cause, &userError) {
		return cause
	}
	return userErrorf(cause, format, a...)
}
