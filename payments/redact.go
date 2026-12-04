package payments

import "log/slog"

// redactedValue replaces every set personal field in formatted output
// (REL-03).
const redactedValue = "[REDACTED]"

// redact returns redactedValue when value is set and "" otherwise, so output
// shows whether a personal field was set without its content.
func redact(value string) string {
	if value == "" {
		return ""
	}
	return redactedValue
}

// String formats p with the personal fields of Sender and Destination masked
// by their own String.
func (p SubmitParams) String() string {
	return "payments.SubmitParams" + p.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (p SubmitParams) GoString() string {
	return p.String()
}

// LogValue returns p as a slog group with Sender and Destination masked by
// their own LogValue. json.Marshal, and slog JSON of a slice or map of
// SubmitParams, bypass the masking.
func (p SubmitParams) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("sequenceId", p.SequenceID),
		slog.Any("channelType", p.ChannelType),
		slog.String("country", p.Country),
		slog.String("currency", p.Currency),
		slog.Any("amount", p.Amount),
		slog.Any("localAmount", p.LocalAmount),
		slog.String("reason", p.Reason),
		slog.Any("customerType", p.CustomerType),
		slog.String("customerUID", p.CustomerUID),
		slog.Bool("forceAccept", p.ForceAccept),
		slog.Any("sender", p.Sender),
		slog.Any("destination", p.Destination),
	)
}

// String formats s with Name, Phone, Address, DateOfBirth, Email, IDNumber,
// AdditionalIDNumber, BusinessName and BusinessID shown as [REDACTED] when
// set.
func (s Sender) String() string {
	return "payments.Sender" + s.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (s Sender) GoString() string {
	return s.String()
}

// LogValue returns s as a slog group that masks the same fields as String.
// json.Marshal, and slog JSON of a slice or map of Sender, bypass the
// masking.
func (s Sender) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("name", redact(s.Name)),
		slog.String("country", s.Country),
		slog.String("phone", redact(s.Phone)),
		slog.String("address", redact(s.Address)),
		slog.String("dob", redact(s.DateOfBirth)),
		slog.String("email", redact(s.Email)),
		slog.String("idNumber", redact(s.IDNumber)),
		slog.String("idType", s.IDType),
		slog.String("additionalIdType", s.AdditionalIDType),
		slog.String("additionalIdNumber", redact(s.AdditionalIDNumber)),
		slog.String("businessName", redact(s.BusinessName)),
		slog.String("businessId", redact(s.BusinessID)),
	)
}

// String formats d with AccountName and AccountNumber shown as [REDACTED]
// when set.
func (d Destination) String() string {
	return "payments.Destination" + d.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (d Destination) GoString() string {
	return d.String()
}

// LogValue returns d as a slog group that masks the same fields as String.
// json.Marshal, and slog JSON of a slice or map of Destination, bypass the
// masking.
func (d Destination) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("accountName", redact(d.AccountName)),
		slog.String("accountNumber", redact(d.AccountNumber)),
		slog.Any("accountType", d.AccountType),
		slog.String("accountBank", d.AccountBank),
		slog.String("networkId", d.NetworkID),
	)
}
