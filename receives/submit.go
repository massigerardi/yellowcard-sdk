package receives

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// SubmitParams is the request body of POST /business/receive in the
// Africa shape from reference/submit-receive-africa.md. Other regional shapes
// are not modelled (CD-28), and there is no channelId field (CD-30).
//
// SequenceID is the caller's idempotency key. The SDK never generates,
// defaults or changes it.
//
// Set exactly one of Amount (USD) and LocalAmount (local currency). Presence
// counts, so a non-nil zero amount is sent as 0.
//
// RedirectURL is required when Country is ZA, or CI with ChannelType momo
// (hosted checkout), and a RedirectURL that is set must be an absolute http or
// https URL; Validate checks both (CD-41, CD-58).
//
// Required fields are always sent. Unset optional fields are omitted.
// DirectSettlement is a *bool so false can be sent explicitly: new(false)
// sends false and nil omits the field (CD-14).
type SubmitParams struct {
	SequenceID       string              `json:"sequenceId"`
	ChannelType      shared.ChannelType  `json:"channelType"`           // bank or momo
	Country          string              `json:"country"`               // ISO-3166 alpha-2
	Currency         string              `json:"currency"`              // local currency code
	Amount           *shared.Amount      `json:"amount,omitempty"`      // value in USD
	LocalAmount      *shared.Amount      `json:"localAmount,omitempty"` // value in the local currency
	CustomerType     shared.CustomerType `json:"customerType"`          // retail or institution
	CustomerUID      string              `json:"customerUID"`           // the caller's identifier for the payer
	Recipient        Recipient           `json:"recipient"`
	Source           Source              `json:"source"`
	ForceAccept      bool                `json:"forceAccept,omitempty"` // accept on creation, skipping manual approval
	WalletID         string              `json:"walletId,omitempty"`    // sub-wallet to credit instead of the default partner wallet
	DirectSettlement *bool               `json:"directSettlement,omitempty"`
	SettlementInfo   *SettlementInfo     `json:"settlementInfo,omitempty"` // required when DirectSettlement is true
	RedirectURL      string              `json:"redirectUrl,omitempty"`
}

// Recipient is the payer of a submitted receive: the party that sends
// funds into the collection.
//
// The spec says which fields each customerType needs. A retail payer needs
// Name, Country, Phone, Email, Address, DateOfBirth (MM/DD/YYYY), IDType and
// IDNumber, and a retail payer with Country NG on a receive whose top-level
// country is also NG needs AdditionalIDType and AdditionalIDNumber. An
// institution needs BusinessName and BusinessID, and Email is recommended. The
// SDK checks only the Nigerian additional ID (CD-58), by presence; the server
// checks the rest (CD-33).
type Recipient struct {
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

// Source is the payer account that funds a submitted receive.
// AccountType is required. For momo, AccountNumber (the mobile money number
// in international format) and NetworkID are required too.
type Source struct {
	AccountName   string             `json:"accountName,omitempty"`
	AccountNumber string             `json:"accountNumber,omitempty"`
	AccountType   shared.AccountType `json:"accountType"` // bank or momo
	NetworkID     string             `json:"networkId,omitempty"`
}

// Validate checks the Africa-shape params (CD-28) locally and returns every
// violation as a *shared.ValidationError joined with errors.Join, or nil when
// the params are valid. Each Field is the JSON dotted path, such as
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
// From the Africa corridor rules the spec states (CD-58), Validate also
// requires recipient.additionalIdType and recipient.additionalIdNumber when
// country and recipient.country are both exactly NG and customerType is
// retail, a RedirectURL when country is exactly ZA, or exactly CI with
// channelType momo, and a leading + on a momo source.accountNumber.
//
// Validate does not check the other recipient fields each customerType needs
// (see Recipient), the additional ID type value or the institution email
// (CD-33). The server still enforces all of them.
func (p SubmitParams) Validate() error {
	var violations []error
	violations = append(violations, p.requiredViolations()...)
	violations = append(violations, request.EnumViolations("channelType", p.ChannelType, shared.ChannelTypeBank, shared.ChannelTypeMomo)...)
	violations = append(violations, request.EnumViolations("customerType", p.CustomerType, shared.CustomerTypeRetail, shared.CustomerTypeInstitution)...)
	violations = append(violations, request.EnumViolations("source.accountType", p.Source.AccountType, shared.AccountTypeBank, shared.AccountTypeMomo)...)
	violations = append(violations, p.amountViolations()...)
	violations = append(violations, p.momoSourceViolations()...)
	violations = append(violations, p.redirectURLViolations()...)
	violations = append(violations, p.settlementViolations()...)
	violations = append(violations, p.nigerianPayerViolations()...)
	violations = append(violations, p.hostedCheckoutRedirectViolations()...)
	violations = append(violations, p.momoNumberFormatViolations()...)
	return errors.Join(violations...)
}

// requiredViolations reports each empty required string field. sequenceId gets
// no other check.
func (p SubmitParams) requiredViolations() []error {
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
			violations = append(violations, &shared.ValidationError{Field: requiredField.field, Message: "is required"})
		}
	}
	return violations
}

// amountViolations reports a violation unless exactly one of Amount and
// LocalAmount is set.
func (p SubmitParams) amountViolations() []error {
	if (p.Amount == nil) != (p.LocalAmount == nil) {
		return nil
	}
	return []error{&shared.ValidationError{Field: "amount", Message: "set exactly one of amount and localAmount"}}
}

// momoSourceViolations reports a missing account number or network ID on a
// momo source.
func (p SubmitParams) momoSourceViolations() []error {
	if p.Source.AccountType != shared.AccountTypeMomo {
		return nil
	}
	var violations []error
	if p.Source.AccountNumber == "" {
		violations = append(violations, &shared.ValidationError{Field: "source.accountNumber", Message: "is required when source.accountType is momo"})
	}
	if p.Source.NetworkID == "" {
		violations = append(violations, &shared.ValidationError{Field: "source.networkId", Message: "is required when source.accountType is momo"})
	}
	return violations
}

// redirectURLViolations reports a RedirectURL that is set but is not an
// absolute http or https URL with a host.
func (p SubmitParams) redirectURLViolations() []error {
	if p.RedirectURL == "" {
		return nil
	}
	parsed, err := url.Parse(p.RedirectURL)
	if err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "" {
		return nil
	}
	return []error{&shared.ValidationError{Field: "redirectUrl", Message: "must be an absolute http or https URL"}}
}

// settlementViolations applies the CD-32 settlementInfo rules when
// DirectSettlement is true. DestinationVaultID is not checked.
func (p SubmitParams) settlementViolations() []error {
	if p.DirectSettlement == nil || !*p.DirectSettlement {
		return nil
	}
	info := p.SettlementInfo
	if info == nil {
		return []error{&shared.ValidationError{Field: "settlementInfo", Message: "is required when directSettlement is true"}}
	}
	var violations []error
	if info.CryptoCurrency == "" {
		violations = append(violations, &shared.ValidationError{Field: "settlementInfo.cryptoCurrency", Message: "is required"})
	}
	if info.CryptoNetwork == "" {
		violations = append(violations, &shared.ValidationError{Field: "settlementInfo.cryptoNetwork", Message: "is required"})
	}
	if info.WalletAddress == "" && !info.InternalVault {
		violations = append(violations, &shared.ValidationError{Field: "settlementInfo.walletAddress", Message: "is required unless internalVault is true"})
	}
	return violations
}

// Submit creates a receive (collection) in the Africa shape (CD-28) with
// POST /business/receive and returns the created collection.
//
// Submit calls params.Validate first and returns its error without sending a
// request. A non-2xx response returns *shared.APIError. SequenceID is the
// caller's idempotency key: the SDK never generates or changes it, never
// deduplicates and never retries. After a timeout or a 5xx, look the receive
// up by its sequence ID (GET /business/receive/sequence-id/{id}) before
// resubmitting, because the first request may have created it.
// https://sandbox.api.yellowcard.io/business/receive
func (s *Service) Submit(ctx context.Context, params SubmitParams) (*Collection, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var collection Collection
	if err := s.client.Post(ctx, pathReceive, params, &collection); err != nil {
		return nil, err
	}
	return &collection, nil
}
