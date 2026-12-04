package receives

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

// String formats p with the personal fields of Recipient and Source masked by
// their own String.
func (p SubmitParams) String() string {
	return "receives.SubmitParams" + p.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (p SubmitParams) GoString() string {
	return p.String()
}

// LogValue returns p as a slog group with Recipient and Source masked by
// their own LogValue. json.Marshal, and slog JSON of a slice or map of
// SubmitParams, bypass the masking.
func (p SubmitParams) LogValue() slog.Value {
	directSettlement := slog.AnyValue(nil)
	if p.DirectSettlement != nil {
		directSettlement = slog.BoolValue(*p.DirectSettlement)
	}
	return slog.GroupValue(
		slog.String("sequenceId", p.SequenceID),
		slog.Any("channelType", p.ChannelType),
		slog.String("country", p.Country),
		slog.String("currency", p.Currency),
		slog.Any("amount", p.Amount),
		slog.Any("localAmount", p.LocalAmount),
		slog.Any("customerType", p.CustomerType),
		slog.String("customerUID", p.CustomerUID),
		slog.Any("recipient", p.Recipient),
		slog.Any("source", p.Source),
		slog.Bool("forceAccept", p.ForceAccept),
		slog.String("walletId", p.WalletID),
		slog.Attr{Key: "directSettlement", Value: directSettlement},
		slog.Any("settlementInfo", p.SettlementInfo),
		slog.String("redirectUrl", p.RedirectURL),
	)
}

// String formats r with Name, Phone, Email, Address, DateOfBirth, IDNumber,
// AdditionalIDNumber, BusinessName, BusinessID and VerifiableCredentials
// shown as [REDACTED] when set.
func (r Recipient) String() string {
	return "receives.Recipient" + r.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (r Recipient) GoString() string {
	return r.String()
}

// LogValue returns r as a slog group that masks the same fields as String.
// json.Marshal, and slog JSON of a slice or map of Recipient, bypass the
// masking.
func (r Recipient) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("name", redact(r.Name)),
		slog.String("country", r.Country),
		slog.String("phone", redact(r.Phone)),
		slog.String("email", redact(r.Email)),
		slog.String("address", redact(r.Address)),
		slog.String("dob", redact(r.DateOfBirth)),
		slog.String("idType", r.IDType),
		slog.String("idNumber", redact(r.IDNumber)),
		slog.String("additionalIdType", r.AdditionalIDType),
		slog.String("additionalIdNumber", redact(r.AdditionalIDNumber)),
		slog.String("businessName", redact(r.BusinessName)),
		slog.String("businessId", redact(r.BusinessID)),
		slog.String("verifiableCredentials", redact(string(r.VerifiableCredentials))),
	)
}

// String formats s with AccountName and AccountNumber shown as [REDACTED]
// when set.
func (s Source) String() string {
	return "receives.Source" + s.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (s Source) GoString() string {
	return s.String()
}

// LogValue returns s as a slog group that masks the same fields as String.
// json.Marshal, and slog JSON of a slice or map of Source, bypass the
// masking.
func (s Source) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("accountName", redact(s.AccountName)),
		slog.String("accountNumber", redact(s.AccountNumber)),
		slog.Any("accountType", s.AccountType),
		slog.String("networkId", s.NetworkID),
	)
}

// String formats c with the personal fields of Recipient, Source and
// TravelRuleData masked by their own String.
func (c Collection) String() string {
	return "receives.Collection" + c.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (c Collection) GoString() string {
	return c.String()
}

// LogValue returns c as a slog group with Recipient, Source and
// TravelRuleData masked by their own LogValue. json.Marshal, and slog JSON of
// a slice or map of Collection, such as a List result, bypass the masking.
func (c Collection) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", c.ID),
		slog.String("channelId", c.ChannelID),
		slog.Any("channelType", c.ChannelType),
		slog.String("partnerId", c.PartnerID),
		slog.String("currency", c.Currency),
		slog.String("country", c.Country),
		slog.Any("amount", c.Amount),
		slog.Any("convertedAmount", c.ConvertedAmount),
		slog.Any("rate", c.Rate),
		slog.Any("recipient", c.Recipient),
		slog.Any("source", c.Source),
		slog.String("sequenceId", c.SequenceID),
		slog.String("reason", c.Reason),
		slog.Any("createdAt", c.CreatedAt),
		slog.Any("updatedAt", c.UpdatedAt),
		slog.Any("expiresAt", c.ExpiresAt),
		slog.Any("status", c.Status),
		slog.Any("bankInfo", c.BankInfo),
		slog.String("reference", c.Reference),
		slog.Int("refundRetry", c.RefundRetry),
		slog.Any("serviceFeeAmountUSD", c.ServiceFeeAmountUSD),
		slog.Any("serviceFeeAmountLocal", c.ServiceFeeAmountLocal),
		slog.Any("networkFeeAmountUSD", c.NetworkFeeAmountUSD),
		slog.Any("networkFeeAmountLocal", c.NetworkFeeAmountLocal),
		slog.Any("partnerFeeAmountUSD", c.PartnerFeeAmountUSD),
		slog.Any("partnerFeeAmountLocal", c.PartnerFeeAmountLocal),
		slog.Any("refundFeeAmountUSD", c.RefundFeeAmountUSD),
		slog.Any("refundFeeAmountLocal", c.RefundFeeAmountLocal),
		slog.Bool("forceAccept", c.ForceAccept),
		slog.Bool("directSettlement", c.DirectSettlement),
		slog.Bool("fiatSettlement", c.FiatSettlement),
		slog.Any("settlementStatus", c.SettlementStatus),
		slog.String("redirectUrl", c.RedirectURL),
		slog.Any("travelRuleData", c.TravelRuleData),
		slog.Any("metaData", c.MetaData),
		slog.String("fiatWallet", c.FiatWallet),
		slog.String("customerUID", c.CustomerUID),
		slog.String("errorCode", c.ErrorCode),
		slog.Any("settlementInfo", c.SettlementInfo),
	)
}

// String formats d with FirstName and LastName shown as [REDACTED] when set.
func (d CollectionTravelRuleData) String() string {
	return "receives.CollectionTravelRuleData" + d.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (d CollectionTravelRuleData) GoString() string {
	return d.String()
}

// LogValue returns d as a slog group that masks the same fields as String.
// json.Marshal, and slog JSON of a slice or map of CollectionTravelRuleData,
// bypass the masking.
func (d CollectionTravelRuleData) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("firstName", redact(d.FirstName)),
		slog.String("lastName", redact(d.LastName)),
		slog.String("purpose", d.Purpose),
	)
}
