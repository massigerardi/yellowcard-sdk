package fees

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

// String formats p with AccountNumber and AccountName shown as [REDACTED]
// when set.
func (p BankAccountResolveParams) String() string {
	return "fees.BankAccountResolveParams" + p.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (p BankAccountResolveParams) GoString() string {
	return p.String()
}

// LogValue returns p as a slog group that masks the same fields as String.
// json.Marshal, and slog JSON of a slice or map of BankAccountResolveParams,
// bypass the masking.
func (p BankAccountResolveParams) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("accountNumber", redact(p.AccountNumber)),
		slog.String("networkId", p.NetworkID),
		slog.String("accountName", redact(p.AccountName)),
		slog.String("accountBank", p.AccountBank),
	)
}

// String formats a with AccountNumber and AccountName shown as [REDACTED]
// when set.
func (a BankAccount) String() string {
	return "fees.BankAccount" + a.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (a BankAccount) GoString() string {
	return a.String()
}

// LogValue returns a as a slog group that masks the same fields as String.
// json.Marshal, and slog JSON of a slice or map of BankAccount, bypass the
// masking.
func (a BankAccount) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("accountNumber", redact(a.AccountNumber)),
		slog.String("accountName", redact(a.AccountName)),
		slog.String("accountBank", a.AccountBank),
	)
}
