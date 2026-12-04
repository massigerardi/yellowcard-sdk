package transactions

import (
	"log/slog"
	"strconv"
)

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

// String formats p with TravelRuleData shown as [REDACTED] when it has
// entries, and SenderDetails masked by its own String.
func (p CustodySendCreateParams) String() string {
	return "transactions.CustodySendCreateParams" + p.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (p CustodySendCreateParams) GoString() string {
	return p.String()
}

// LogValue returns p as a slog group that masks the same fields as String,
// with SenderDetails masked by its own LogValue. json.Marshal, and slog JSON
// of a slice or map of CustodySendCreateParams, bypass the masking.
func (p CustodySendCreateParams) LogValue() slog.Value {
	travelRuleData := ""
	if len(p.TravelRuleData) > 0 {
		travelRuleData = redactedValue
	}
	senderDetails := slog.AnyValue(nil)
	if p.SenderDetails != nil {
		senderDetails = slog.AnyValue(*p.SenderDetails)
	}
	return slog.GroupValue(
		slog.String("token", p.Token),
		slog.Any("amount", p.Amount),
		slog.Any("destination", p.Destination),
		slog.String("vaultId", p.VaultID),
		slog.String("sequenceId", p.SequenceID),
		slog.String("endUserId", p.EndUserID),
		slog.String("countryCode", p.CountryCode),
		slog.String("travelRuleData", travelRuleData),
		slog.Attr{Key: "senderDetails", Value: senderDetails},
	)
}

// String formats d with FirstName, LastName, DOB and IDNumber shown as
// [REDACTED] when set.
func (d CustodySenderDetails) String() string {
	return "transactions.CustodySenderDetails" + d.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (d CustodySenderDetails) GoString() string {
	return d.String()
}

// LogValue returns d as a slog group that masks the same fields as String.
// json.Marshal, and slog JSON of a slice or map of CustodySenderDetails,
// bypass the masking.
func (d CustodySenderDetails) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("firstName", redact(d.FirstName)),
		slog.String("lastName", redact(d.LastName)),
		slog.String("country", d.Country),
		slog.String("dob", redact(d.DOB)),
		slog.String("idNumber", redact(d.IDNumber)),
		slog.String("idType", d.IDType),
	)
}

// String formats p with each transaction's TravelRuleData masked by
// shared.CustodyTransaction's String.
func (p CustodyTransactionPage) String() string {
	return "transactions.CustodyTransactionPage" + p.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (p CustodyTransactionPage) GoString() string {
	return p.String()
}

// LogValue returns p as a slog group with Transactions as a group keyed by
// index, so each transaction is masked by its own LogValue. json.Marshal,
// and slog JSON of a slice or map of CustodyTransactionPage, bypass the
// masking.
func (p CustodyTransactionPage) LogValue() slog.Value {
	transactions := make([]slog.Attr, len(p.Transactions))
	for index, transaction := range p.Transactions {
		transactions[index] = slog.Any(strconv.Itoa(index), transaction)
	}
	return slog.GroupValue(
		slog.Attr{Key: "transactions", Value: slog.GroupValue(transactions...)},
		slog.Any("pagination", p.Pagination),
	)
}
