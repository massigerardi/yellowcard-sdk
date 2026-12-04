package testkit

import (
	"errors"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// HasValidationError reports whether err (or any error joined into it) is a
// *shared.ValidationError for the given field.
func HasValidationError(err error, field string) bool {
	for _, e := range FlattenErrors(err) {
		var validationErr *shared.ValidationError
		if errors.As(e, &validationErr) && validationErr.Field == field {
			return true
		}
	}
	return false
}

// FlattenErrors returns the leaf errors of err, unwrapping every errors.Join.
func FlattenErrors(err error) []error {
	if err == nil {
		return nil
	}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		var leaves []error
		for _, e := range joined.Unwrap() {
			leaves = append(leaves, FlattenErrors(e)...)
		}
		return leaves
	}
	return []error{err}
}
