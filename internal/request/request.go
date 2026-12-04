// Package request holds the request-building helpers that more than one
// service package needs: path segment escaping, enum validation and the list
// query encoder.
package request

import (
	"net/url"
	"slices"
	"strings"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// PathSegment returns value escaped with url.PathEscape for use as one path
// segment. url.PathEscape leaves "", "." and ".." unchanged, and those would
// change the path the request is sent to, so PathSegment rejects them with a
// *shared.ValidationError for field.
func PathSegment(field, value string) (string, error) {
	if value == "" || value == "." || value == ".." {
		return "", &shared.ValidationError{Field: field, Message: "must be a non-empty ID other than . or .."}
	}
	return url.PathEscape(value), nil
}

// EnumViolations reports an empty value as required and a value outside
// allowed as invalid. It compares exact strings.
func EnumViolations[T ~string](field string, value T, allowed ...T) []error {
	if value == "" {
		return []error{&shared.ValidationError{Field: field, Message: "is required"}}
	}
	if slices.Contains(allowed, value) {
		return nil
	}
	names := make([]string, len(allowed))
	for i, allowedValue := range allowed {
		names[i] = string(allowedValue)
	}
	return []error{&shared.ValidationError{Field: field, Message: "must be one of " + strings.Join(names, ", ")}}
}
