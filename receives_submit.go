package yellowcard

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
)

// ReceiveSubmitParams is the request body of POST /business/receive in the
// Africa shape from reference/submit-receive-africa.md. Other regional shapes
// are not modelled (CD-28), and there is no channelId field (CD-30).
//
// SequenceID is the caller's idempotency key. The SDK never generates,
// defaults or changes it.
//
// Set exactly one of Amount (USD) and LocalAmount (local currency). Presence
// counts, so a non-nil zero amount is sent as 0.
//
// The server requires RedirectURL on hosted-checkout channels, for example in
// South Africa and Côte d'Ivoire. The SDK does not check that corridor rule
// (EXT-05); it only checks that a RedirectURL that is set is an absolute http
// or https URL.
//
// Required fields are always sent. Unset optional fields are omitted.
// DirectSettlement is a *bool so false can be sent explicitly: new(false)
// sends false and nil omits the field (CD-14).
type ReceiveSubmitParams struct {
	SequenceID       string                 `json:"sequenceId"`
	ChannelType      ChannelType            `json:"channelType"`           // bank or momo
	Country          string                 `json:"country"`               // ISO-3166 alpha-2
	Currency         string                 `json:"currency"`              // local currency code
	Amount           *Amount                `json:"amount,omitempty"`      // value in USD
	LocalAmount      *Amount                `json:"localAmount,omitempty"` // value in the local currency
	CustomerType     CustomerType           `json:"customerType"`          // retail or institution
	CustomerUID      string                 `json:"customerUID"`           // the caller's identifier for the payer
	Recipient        ReceiveRecipient       `json:"recipient"`
	Source           ReceiveSource          `json:"source"`
	ForceAccept      bool                   `json:"forceAccept,omitempty"` // accept on creation, skipping manual approval
	WalletID         string                 `json:"walletId,omitempty"`    // sub-wallet to credit instead of the default partner wallet
	DirectSettlement *bool                  `json:"directSettlement,omitempty"`
	SettlementInfo   *ReceiveSettlementInfo `json:"settlementInfo,omitempty"` // required when DirectSettlement is true
	RedirectURL      string                 `json:"redirectUrl,omitempty"`
}

// ReceiveRecipient is the payer of a submitted receive: the party that sends
// funds into the collection.
//
// The spec says which fields each customerType needs, and the SDK checks none
// of them (CD-33). A retail payer needs Name, Country, Phone, Email, Address,
// DateOfBirth (MM/DD/YYYY), IDType and IDNumber, and a Nigerian retail payer
// also needs AdditionalIDType and AdditionalIDNumber. An institution needs
// BusinessName and BusinessID, and Email is recommended.
type ReceiveRecipient struct {
	Name               string `json:"name,omitempty"`
	Country            string `json:"country,omitempty"`
	Phone              string `json:"phone,omitempty"` // international format with a leading +
	Email              string `json:"email,omitempty"`
	Address            string `json:"address,omitempty"`
	DateOfBirth        string `json:"dob,omitempty"` // MM/DD/YYYY
	IDType             string `json:"idType,omitempty"`
	IDNumber           string `json:"idNumber,omitempty"`
	AdditionalIDType   string `json:"additionalIdType,omitempty"`
	AdditionalIDNumber string `json:"additionalIdNumber,omitempty"`
	BusinessName       string `json:"businessName,omitempty"`
	BusinessID         string `json:"businessId,omitempty"`

	// VerifiableCredentials is the optional verifiable-credentials payload
	// used for tbDEX flows. It is sent as given.
	VerifiableCredentials json.RawMessage `json:"verifiableCredentials,omitempty"`
}

// ReceiveSource is the payer account that funds a submitted receive.
// AccountType is required. For momo, AccountNumber (the mobile money number
// in international format) and NetworkID are required too.
type ReceiveSource struct {
	AccountName   string      `json:"accountName,omitempty"`
	AccountNumber string      `json:"accountNumber,omitempty"`
	AccountType   AccountType `json:"accountType"` // bank or momo
	NetworkID     string      `json:"networkId,omitempty"`
}

// Validate checks the Africa-shape params (CD-28) locally and returns every
// violation as a *ValidationError joined with errors.Join, or nil when the
// params are valid. Each Field is the JSON dotted path, such as
// source.accountType; match the violations with errors.As. Submit calls
// Validate before it sends anything.
//
// Validate requires sequenceId, the caller's idempotency key, which the SDK
// never generates, and country, currency and customerUID. It requires
// channelType and source.accountType to be bank or momo and customerType to be
// retail or institution, compared exactly, so "Bank" is rejected. Those three
// request enums are checked strictly even though responses decode unknown
// values (CD-40). It also requires exactly one of Amount (USD) and LocalAmount
// (local currency), where a non-nil zero amount counts as set,
// source.accountNumber and source.networkId for a momo source, an absolute
// http or https RedirectURL when one is set, and the settlementInfo fields of
// CD-32 when DirectSettlement is true.
//
// Validate does not check the recipient fields each customerType needs (see
// ReceiveRecipient), the Nigerian additional ID or the institution email
// (CD-33). Nor does it check that hosted-checkout channels, for example in
// South Africa and Côte d'Ivoire, have a RedirectURL; EXT-05 owns that
// corridor rule. The server still enforces all of them.
func (p ReceiveSubmitParams) Validate() error {
	var violations []error
	violations = append(violations, p.requiredViolations()...)
	violations = append(violations, enumViolations("channelType", p.ChannelType, ChannelTypeBank, ChannelTypeMomo)...)
	violations = append(violations, enumViolations("customerType", p.CustomerType, CustomerTypeRetail, CustomerTypeInstitution)...)
	violations = append(violations, enumViolations("source.accountType", p.Source.AccountType, AccountTypeBank, AccountTypeMomo)...)
	violations = append(violations, p.amountViolations()...)
	violations = append(violations, p.momoSourceViolations()...)
	violations = append(violations, p.redirectURLViolations()...)
	violations = append(violations, p.settlementViolations()...)
	return errors.Join(violations...)
}

// requiredViolations reports each empty required string field. sequenceId gets
// no other check.
func (p ReceiveSubmitParams) requiredViolations() []error {
	required := []struct {
		field string
		value string
	}{
		{"sequenceId", p.SequenceID},
		{"country", p.Country},
		{"currency", p.Currency},
		{"customerUID", p.CustomerUID},
	}
	var violations []error
	for _, requiredField := range required {
		if requiredField.value == "" {
			violations = append(violations, &ValidationError{Field: requiredField.field, Message: "is required"})
		}
	}
	return violations
}

// enumViolations reports an empty value as required and a value outside
// allowed as invalid. It compares exact strings.
func enumViolations[T ~string](field string, value T, allowed ...T) []error {
	if value == "" {
		return []error{&ValidationError{Field: field, Message: "is required"}}
	}
	if slices.Contains(allowed, value) {
		return nil
	}
	names := make([]string, len(allowed))
	for i, allowedValue := range allowed {
		names[i] = string(allowedValue)
	}
	return []error{&ValidationError{Field: field, Message: "must be one of " + strings.Join(names, ", ")}}
}

// amountViolations reports a violation unless exactly one of Amount and
// LocalAmount is set.
func (p ReceiveSubmitParams) amountViolations() []error {
	if (p.Amount == nil) != (p.LocalAmount == nil) {
		return nil
	}
	return []error{&ValidationError{Field: "amount", Message: "set exactly one of amount and localAmount"}}
}

// momoSourceViolations reports a missing account number or network ID on a
// momo source.
func (p ReceiveSubmitParams) momoSourceViolations() []error {
	if p.Source.AccountType != AccountTypeMomo {
		return nil
	}
	var violations []error
	if p.Source.AccountNumber == "" {
		violations = append(violations, &ValidationError{Field: "source.accountNumber", Message: "is required when source.accountType is momo"})
	}
	if p.Source.NetworkID == "" {
		violations = append(violations, &ValidationError{Field: "source.networkId", Message: "is required when source.accountType is momo"})
	}
	return violations
}

// redirectURLViolations reports a RedirectURL that is set but is not an
// absolute http or https URL with a host.
func (p ReceiveSubmitParams) redirectURLViolations() []error {
	if p.RedirectURL == "" {
		return nil
	}
	parsed, err := url.Parse(p.RedirectURL)
	if err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "" {
		return nil
	}
	return []error{&ValidationError{Field: "redirectUrl", Message: "must be an absolute http or https URL"}}
}

// settlementViolations applies the CD-32 settlementInfo rules when
// DirectSettlement is true. DestinationVaultID is not checked.
func (p ReceiveSubmitParams) settlementViolations() []error {
	if p.DirectSettlement == nil || !*p.DirectSettlement {
		return nil
	}
	info := p.SettlementInfo
	if info == nil {
		return []error{&ValidationError{Field: "settlementInfo", Message: "is required when directSettlement is true"}}
	}
	var violations []error
	if info.CryptoCurrency == "" {
		violations = append(violations, &ValidationError{Field: "settlementInfo.cryptoCurrency", Message: "is required"})
	}
	if info.CryptoNetwork == "" {
		violations = append(violations, &ValidationError{Field: "settlementInfo.cryptoNetwork", Message: "is required"})
	}
	if info.WalletAddress == "" && !info.InternalVault {
		violations = append(violations, &ValidationError{Field: "settlementInfo.walletAddress", Message: "is required unless internalVault is true"})
	}
	return violations
}

// Submit creates a receive (collection) in the Africa shape (CD-28) with
// POST /business/receive and returns the created collection.
//
// Submit calls params.Validate first and returns its error without sending a
// request. A non-2xx response returns *APIError. SequenceID is the caller's
// idempotency key: the SDK never generates or changes it, never deduplicates
// and never retries. After a timeout or a 5xx, look the receive up by its
// sequence ID (GET /business/receive/sequence-id/{id}) before resubmitting,
// because the first request may have created it.
// https://sandbox.api.yellowcard.io/business/receive
func (s *ReceivesService) Submit(ctx context.Context, params ReceiveSubmitParams) (*Collection, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var collection Collection
	if err := s.client.post(ctx, pathReceive, params, &collection); err != nil {
		return nil, err
	}
	return &collection, nil
}
