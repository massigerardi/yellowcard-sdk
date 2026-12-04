package webhooks

import "log/slog"

// redactedValue replaces the apiKey and the raw payload in formatted output
// (REL-03).
const redactedValue = "[REDACTED]"

// redact returns redactedValue when value is set and "" otherwise, so output
// shows whether a field was set without its content.
func redact(value string) string {
	if value == "" {
		return ""
	}
	return redactedValue
}

// String formats e with APIKey and Raw, the full payload that includes the
// apiKey, shown as [REDACTED] when set.
func (e WebhookEvent) String() string {
	return "webhooks.WebhookEvent" + e.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (e WebhookEvent) GoString() string {
	return e.String()
}

// LogValue returns e as a slog group that masks the same fields as String.
// json.Marshal, and slog JSON of a slice or map of WebhookEvent, bypass the
// masking.
func (e WebhookEvent) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", e.ID),
		slog.String("sequenceId", e.SequenceID),
		slog.Any("status", e.Status),
		slog.String("apiKey", redact(e.APIKey)),
		slog.Any("event", e.Event),
		slog.String("errorCode", e.ErrorCode),
		slog.Any("executedAt", e.ExecutedAt),
		slog.String("raw", redact(string(e.Raw))),
	)
}
