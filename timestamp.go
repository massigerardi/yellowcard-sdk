package yellowcard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// Timestamp is a point in time that decodes the formats the API uses (CD-8):
// a JSON integer or numeric string of Unix milliseconds, an RFC 3339 string
// with or without fractional seconds, or null (zero). Unix milliseconds decode
// in UTC. Timestamp encodes as an RFC 3339 string.
type Timestamp struct{ time.Time }

// UnmarshalJSON decodes Unix milliseconds (number or numeric string), an
// RFC 3339 string, or null (zero).
func (t *Timestamp) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*t = Timestamp{}
		return nil
	}
	text := string(data)
	quoted := bytes.HasPrefix(data, []byte(`"`))
	if quoted {
		if err := json.Unmarshal(data, &text); err != nil {
			return fmt.Errorf("yellowcard: invalid timestamp %s: %w", data, err)
		}
	}
	var parsed time.Time
	var err error
	switch {
	case isUnixMillis(text):
		parsed, err = parseUnixMillis(text)
	case quoted:
		parsed, err = time.Parse(time.RFC3339Nano, text)
	default:
		return fmt.Errorf("yellowcard: invalid timestamp %s", data)
	}
	if err != nil {
		return fmt.Errorf("yellowcard: invalid timestamp %s: %w", data, err)
	}
	t.Time = parsed
	return nil
}

// isUnixMillis reports whether text is ASCII digits, optionally led by '-'.
func isUnixMillis(text string) bool {
	if len(text) > 0 && text[0] == '-' {
		text = text[1:]
	}
	if text == "" {
		return false
	}
	for _, character := range []byte(text) {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}

// parseUnixMillis converts a Unix-millisecond integer string to a UTC time.
func parseUnixMillis(text string) (time.Time, error) {
	milliseconds, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	return time.UnixMilli(milliseconds).UTC(), nil
}
