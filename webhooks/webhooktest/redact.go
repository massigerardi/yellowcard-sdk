package webhooktest

import "log/slog"

// redactedValue replaces the apiKey in formatted output (REL-03).
const redactedValue = "[REDACTED]"

// String formats event with APIKey shown as [REDACTED] when set.
func (event Event) String() string {
	return "webhooktest.Event" + event.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (event Event) GoString() string {
	return event.String()
}

// LogValue returns event as a slog group that masks the same fields as
// String. json.Marshal and Body, and slog JSON of a slice or map of Event,
// bypass the masking.
func (event Event) LogValue() slog.Value {
	apiKey := ""
	if event.APIKey != "" {
		apiKey = redactedValue
	}
	return slog.GroupValue(
		slog.String("id", event.ID),
		slog.String("sequenceId", event.SequenceID),
		slog.Any("status", event.Status),
		slog.String("apiKey", apiKey),
		slog.Any("event", event.Event),
		slog.String("errorCode", event.ErrorCode),
		slog.Time("executedAt", event.ExecutedAt),
	)
}
