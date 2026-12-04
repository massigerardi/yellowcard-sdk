package shared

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

// redactMap returns redactedValue when values has entries and "" otherwise.
func redactMap(values map[string]any) string {
	if len(values) == 0 {
		return ""
	}
	return redactedValue
}

// String formats d with Name, Phone, Address, DOB, Email, IDNumber,
// AdditionalIDNumber, BusinessName, BusinessID, Alias and
// VerifiableCredentials shown as [REDACTED] when set.
func (d CustomerDetails) String() string {
	return "shared.CustomerDetails" + d.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (d CustomerDetails) GoString() string {
	return d.String()
}

// LogValue returns d as a slog group that masks the same fields as String.
// json.Marshal, and slog JSON of a slice or map of CustomerDetails, bypass
// the masking.
func (d CustomerDetails) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("name", redact(d.Name)),
		slog.String("country", d.Country),
		slog.String("phone", redact(d.Phone)),
		slog.String("address", redact(d.Address)),
		slog.String("dob", redact(d.DOB)),
		slog.String("email", redact(d.Email)),
		slog.String("idNumber", redact(d.IDNumber)),
		slog.String("idType", d.IDType),
		slog.String("additionalIdNumber", redact(d.AdditionalIDNumber)),
		slog.String("additionalIdType", d.AdditionalIDType),
		slog.String("businessName", redact(d.BusinessName)),
		slog.String("businessId", redact(d.BusinessID)),
		slog.String("alias", redact(d.Alias)),
		slog.String("verifiableCredentials", redact(string(d.VerifiableCredentials))),
	)
}

// String formats a with AccountNumber, AccountName, PhoneNumber, FirstName,
// LastName, Email, Phone, BusinessName, BusinessID, BusinessAddress,
// DocumentReferenceNumber, TaxID, City, Address, State, PostalCode, Memo,
// IDNumber and Occupation shown as [REDACTED] when set.
func (a FiatAccount) String() string {
	return "shared.FiatAccount" + a.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (a FiatAccount) GoString() string {
	return a.String()
}

// LogValue returns a as a slog group that masks the same fields as String.
// json.Marshal, and slog JSON of a slice or map of FiatAccount, bypass the
// masking.
func (a FiatAccount) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("accountNumber", redact(a.AccountNumber)),
		slog.Any("accountType", a.AccountType),
		slog.String("accountBank", a.AccountBank),
		slog.String("networkId", a.NetworkID),
		slog.String("networkName", a.NetworkName),
		slog.String("country", a.Country),
		slog.String("accountName", redact(a.AccountName)),
		slog.String("phoneNumber", redact(a.PhoneNumber)),
		slog.String("branch", a.Branch),
		slog.String("branchCode", a.BranchCode),
		slog.String("swiftCode", a.SwiftCode),
		slog.String("routingNumber", a.RoutingNumber),
		slog.String("firstName", redact(a.FirstName)),
		slog.String("lastName", redact(a.LastName)),
		slog.String("email", redact(a.Email)),
		slog.String("phone", redact(a.Phone)),
		slog.String("businessName", redact(a.BusinessName)),
		slog.String("businessId", redact(a.BusinessID)),
		slog.String("businessAddress", redact(a.BusinessAddress)),
		slog.String("documentReferenceNumber", redact(a.DocumentReferenceNumber)),
		slog.String("taxId", redact(a.TaxID)),
		slog.String("bankAccountType", a.BankAccountType),
		slog.String("outboundTransactionType", a.OutboundTransactionType),
		slog.String("city", redact(a.City)),
		slog.String("address", redact(a.Address)),
		slog.String("state", redact(a.State)),
		slog.String("postalCode", redact(a.PostalCode)),
		slog.String("memo", redact(a.Memo)),
		slog.String("sortCode", a.SortCode),
		slog.String("bankName", a.BankName),
		slog.String("bankAddress", a.BankAddress),
		slog.String("bankCity", a.BankCity),
		slog.String("bankPostalCode", a.BankPostalCode),
		slog.String("bankCountry", a.BankCountry),
		slog.String("pixKeyType", a.PixKeyType),
		slog.String("idType", a.IDType),
		slog.String("idNumber", redact(a.IDNumber)),
		slog.String("occupation", redact(a.Occupation)),
	)
}

// String formats p with IdentificationNumber and CUIT shown as [REDACTED]
// when set, and Sender and Destination masked by their own String.
func (p Payment) String() string {
	return "shared.Payment" + p.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (p Payment) GoString() string {
	return p.String()
}

// LogValue returns p as a slog group that masks the same fields as String,
// with Sender and Destination masked by their own LogValue. json.Marshal, and
// slog JSON of a slice or map of Payment, such as a List result, bypass the
// masking.
func (p Payment) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", p.ID),
		slog.String("channelId", p.ChannelID),
		slog.Any("channelType", p.ChannelType),
		slog.String("partnerId", p.PartnerID),
		slog.String("currency", p.Currency),
		slog.String("country", p.Country),
		slog.Any("amount", p.Amount),
		slog.Any("convertedAmount", p.ConvertedAmount),
		slog.Any("rate", p.Rate),
		slog.Any("sender", p.Sender),
		slog.Any("destination", p.Destination),
		slog.String("sequenceId", p.SequenceID),
		slog.String("reason", p.Reason),
		slog.String("sessionId", p.SessionID),
		slog.Any("createdAt", p.CreatedAt),
		slog.Any("updatedAt", p.UpdatedAt),
		slog.Any("expiresAt", p.ExpiresAt),
		slog.Any("status", p.Status),
		slog.Any("serviceFeeAmountUSD", p.ServiceFeeAmountUSD),
		slog.Any("serviceFeeAmountLocal", p.ServiceFeeAmountLocal),
		slog.Any("networkFeeAmountUSD", p.NetworkFeeAmountUSD),
		slog.Any("networkFeeAmountLocal", p.NetworkFeeAmountLocal),
		slog.Any("partnerFeeAmountUSD", p.PartnerFeeAmountUSD),
		slog.Any("partnerFeeAmountLocal", p.PartnerFeeAmountLocal),
		slog.Bool("forceAccept", p.ForceAccept),
		slog.Bool("directSettlement", p.DirectSettlement),
		slog.Bool("fiatSettlement", p.FiatSettlement),
		slog.Any("settlementInfo", p.SettlementInfo),
		slog.String("fiatWallet", p.FiatWallet),
		slog.String("errorCode", p.ErrorCode),
		slog.Any("metaData", p.MetaData),
		slog.String("customerUID", p.CustomerUID),
		slog.String("purposeOfRemittance", p.PurposeOfRemittance),
		slog.String("identificationType", p.IdentificationType),
		slog.String("identificationNumber", redact(p.IdentificationNumber)),
		slog.String("cuit", redact(p.CUIT)),
		slog.Bool("documentRequired", p.DocumentRequired),
		slog.String("documentSource", p.DocumentSource),
		slog.String("generatedDocumentId", p.GeneratedDocumentID),
		slog.Any("totalCryptoReceived", p.TotalCryptoReceived),
		slog.Any("fiatReceived", p.FiatReceived),
	)
}

// String formats t with TravelRuleData shown as [REDACTED] when it has
// entries.
func (t CustodyTransaction) String() string {
	return "shared.CustodyTransaction" + t.LogValue().String()
}

// GoString returns the same text as String, so %#v masks the same fields.
func (t CustodyTransaction) GoString() string {
	return t.String()
}

// LogValue returns t as a slog group that masks the same fields as String.
// json.Marshal, and slog JSON of a slice or map of CustodyTransaction, bypass
// the masking.
func (t CustodyTransaction) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", t.ID),
		slog.String("sequenceId", t.SequenceID),
		slog.String("partnerId", t.PartnerID),
		slog.String("endUserId", t.EndUserID),
		slog.Any("amount", t.Amount),
		slog.Any("networkFee", t.NetworkFee),
		slog.String("token", t.Token),
		slog.String("currency", t.Currency),
		slog.String("network", t.Network),
		slog.String("type", t.Type),
		slog.Any("destinationType", t.DestinationType),
		slog.Any("status", t.Status),
		slog.Any("createdAt", t.CreatedAt),
		slog.Any("updatedAt", t.UpdatedAt),
		slog.String("externalId", t.ExternalID),
		slog.String("transactionHash", t.TransactionHash),
		slog.String("destinationAddress", t.DestinationAddress),
		slog.String("destinationTag", t.DestinationTag),
		slog.String("destinationVaultId", t.DestinationVaultID),
		slog.String("sourceAddress", t.SourceAddress),
		slog.String("sourceVaultId", t.SourceVaultID),
		slog.String("error", t.Error),
		slog.String("countryCode", t.CountryCode),
		slog.String("travelRuleData", redactMap(t.TravelRuleData)),
	)
}
