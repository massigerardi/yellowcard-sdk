package payments

import (
	"errors"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// SubmitParams is the request body of both POST /business/payments and
// POST /business/send, in the Africa shape from reference/submit-send-africa.md
// only (D-01). The generic-region fields (accountType, cuit,
// identificationNumber, identificationType and purposeOfRemittance) are not
// modelled, and there is no channelId field; callers who need them use
// yellowcard.Client.Do (CD-28).
//
// SequenceID is the caller's idempotency key. The SDK never generates,
// defaults or changes it.
//
// Set exactly one of Amount (USD) and LocalAmount (local currency). Presence
// counts, so a non-nil zero amount is sent as 0.
//
// The documented Reason values are gift, bills, groceries, travel, health,
// entertainment, housing, school-fees and other.
//
// An unset CustomerType is omitted, and the server treats it as retail.
type SubmitParams struct {
	SequenceID   string              `json:"sequenceId"`
	ChannelType  shared.ChannelType  `json:"channelType"`           // bank or momo
	Country      string              `json:"country"`               // ISO-3166 alpha-2
	Currency     string              `json:"currency"`              // local currency code
	Amount       *shared.Amount      `json:"amount,omitempty"`      // value in USD
	LocalAmount  *shared.Amount      `json:"localAmount,omitempty"` // value in the local currency
	Reason       string              `json:"reason"`
	CustomerType shared.CustomerType `json:"customerType,omitempty"` // retail or institution; unset means retail
	CustomerUID  string              `json:"customerUID,omitempty"`  // the caller's identifier for the sender
	ForceAccept  bool                `json:"forceAccept,omitempty"`  // accept on creation, skipping manual approval
	Sender       Sender              `json:"sender"`
	Destination  Destination         `json:"destination"`
}

// Sender is the party on whose behalf a payout is sent.
//
// A retail sender (customerType retail or unset) needs Name, Country, Phone,
// Address, DateOfBirth (MM/DD/YYYY), Email, IDType and IDNumber. A retail
// sender with Country NG on a payout whose top-level country is also NG needs
// AdditionalIDType and AdditionalIDNumber (CD-58); Validate checks that both
// are set, and the server checks the ID type value (BVN). An institution needs
// BusinessID, BusinessName and Email.
type Sender struct {
	Name               string `json:"name,omitempty"`
	Country            string `json:"country,omitempty"`
	Phone              string `json:"phone,omitempty"` // international format with a leading +
	Address            string `json:"address,omitempty"`
	DateOfBirth        string `json:"dob,omitempty"` // MM/DD/YYYY
	Email              string `json:"email,omitempty"`
	IDNumber           string `json:"idNumber,omitempty"`
	IDType             string `json:"idType,omitempty"`
	AdditionalIDType   string `json:"additionalIdType,omitempty"`
	AdditionalIDNumber string `json:"additionalIdNumber,omitempty"`
	BusinessName       string `json:"businessName,omitempty"`
	BusinessID         string `json:"businessId,omitempty"`
}

// Destination is the account that receives a payout. NetworkID is the ID of
// a network returned by referencedata.Service.ListNetworks, and AccountBank is
// that network's code.
type Destination struct {
	AccountName   string             `json:"accountName"`
	AccountNumber string             `json:"accountNumber"` // bank account or mobile money number
	AccountType   shared.AccountType `json:"accountType"`   // bank or momo
	AccountBank   string             `json:"accountBank,omitempty"`
	NetworkID     string             `json:"networkId"`
}

// Validate checks the Africa-shape params (CD-28) locally and returns every
// violation as a *shared.ValidationError joined with errors.Join, or nil when
// the params are valid. Each Field is the JSON dotted path, such as
// destination.networkId; match the violations with errors.As. Submit calls
// Validate before it sends anything.
//
// From the spec required list and its x-one-of, Validate requires sequenceId
// (the caller's idempotency key, with no other check), reason, country and
// currency, and exactly one of Amount (USD) and LocalAmount (local currency),
// where a non-nil zero amount counts as set. It requires channelType and
// destination.accountType to be bank or momo (D-05) and a customerType that is
// set to be retail or institution (D-18), compared exactly, so "Bank" is
// rejected; responses still decode unknown values (CD-43).
//
// From YellowCard's support confirmations (D-15, CD-42), Validate also
// requires destination.accountNumber, destination.accountName and
// destination.networkId, the retail sender fields (see Sender) when
// customerType is retail or unset, and sender.businessId,
// sender.businessName and sender.email when customerType is institution.
//
// From the Africa corridor rules the spec states (CD-58), Validate requires
// sender.additionalIdType and sender.additionalIdNumber when country and
// sender.country are both exactly NG and customerType is retail or unset.
//
// Validate leaves the additionalIdType value (BVN), the non-Africa corridor
// rules, amount positivity and the Reason values to the server, which still
// enforces all of them.
func (p SubmitParams) Validate() error {
	var violations []error
	violations = append(violations, p.requiredViolations()...)
	violations = append(violations, request.EnumViolations("channelType", p.ChannelType, shared.ChannelTypeBank, shared.ChannelTypeMomo)...)
	violations = append(violations, request.EnumViolations("destination.accountType", p.Destination.AccountType, shared.AccountTypeBank, shared.AccountTypeMomo)...)
	violations = append(violations, p.amountViolations()...)
	violations = append(violations, p.destinationViolations()...)
	violations = append(violations, p.customerTypeViolations()...)
	violations = append(violations, p.senderViolations()...)
	violations = append(violations, p.nigerianSenderViolations()...)
	return errors.Join(violations...)
}

// payoutField is a request field's JSON dotted path and its value.
type payoutField struct {
	path  string
	value string
}

// emptyPayoutFieldViolations reports each field whose value is empty, with
// message as the violation message.
func emptyPayoutFieldViolations(message string, fields ...payoutField) []error {
	var violations []error
	for _, field := range fields {
		if field.value == "" {
			violations = append(violations, &shared.ValidationError{Field: field.path, Message: message})
		}
	}
	return violations
}

// requiredViolations reports each empty top-level required string field.
func (p SubmitParams) requiredViolations() []error {
	return emptyPayoutFieldViolations("is required",
		payoutField{"sequenceId", p.SequenceID},
		payoutField{"reason", p.Reason},
		payoutField{"country", p.Country},
		payoutField{"currency", p.Currency},
	)
}

// amountViolations reports a violation unless exactly one of Amount and
// LocalAmount is set.
func (p SubmitParams) amountViolations() []error {
	if (p.Amount == nil) != (p.LocalAmount == nil) {
		return nil
	}
	return []error{&shared.ValidationError{Field: "amount", Message: "set exactly one of amount and localAmount"}}
}

// destinationViolations reports each empty destination field that support
// confirmed the server requires (D-15).
func (p SubmitParams) destinationViolations() []error {
	return emptyPayoutFieldViolations("is required",
		payoutField{"destination.accountNumber", p.Destination.AccountNumber},
		payoutField{"destination.accountName", p.Destination.AccountName},
		payoutField{"destination.networkId", p.Destination.NetworkID},
	)
}

// customerTypeViolations reports a customerType that is set but is neither
// retail nor institution. An unset customerType is allowed (D-18).
func (p SubmitParams) customerTypeViolations() []error {
	if p.CustomerType == "" {
		return nil
	}
	return request.EnumViolations("customerType", p.CustomerType, shared.CustomerTypeRetail, shared.CustomerTypeInstitution)
}

// senderViolations reports each empty sender field that the customerType needs
// (D-15). An unknown customerType adds nothing, because
// customerTypeViolations already reports it.
func (p SubmitParams) senderViolations() []error {
	sender := p.Sender
	switch p.CustomerType {
	case "", shared.CustomerTypeRetail:
		return emptyPayoutFieldViolations("is required when customerType is retail or unset",
			payoutField{"sender.name", sender.Name},
			payoutField{"sender.country", sender.Country},
			payoutField{"sender.phone", sender.Phone},
			payoutField{"sender.address", sender.Address},
			payoutField{"sender.dob", sender.DateOfBirth},
			payoutField{"sender.email", sender.Email},
			payoutField{"sender.idType", sender.IDType},
			payoutField{"sender.idNumber", sender.IDNumber},
		)
	case shared.CustomerTypeInstitution:
		return emptyPayoutFieldViolations("is required when customerType is institution",
			payoutField{"sender.businessId", sender.BusinessID},
			payoutField{"sender.businessName", sender.BusinessName},
			payoutField{"sender.email", sender.Email},
		)
	}
	return nil
}
