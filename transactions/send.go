package transactions

import (
	"context"
	"errors"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// pathSends is the exact path of the custody send create, with no trailing
// slash (CD-17). It differs from the fiat GET /business/sends/ only by the
// slash.
const pathSends = "/business/sends"

// CustodySendCreateParams is the body of POST /business/sends
// (reference/create-send.md). VaultID is the source vault. SequenceID is the
// caller's idempotency key; the SDK never generates, defaults or changes it.
// Token is CURRENCY_NETWORK, for example USDT_TRC20.
//
// EXTERNAL sends also need CountryCode, TravelRuleData and SenderDetails, and
// USD_BALANCE sends need SenderDetails (CD-39). EndUserID is optional; the
// server defaults it to the partner ID.
type CustodySendCreateParams struct {
	Token          string                `json:"token"`
	Amount         shared.Amount         `json:"amount"` // in token units, not USD
	Destination    CustodyDestination    `json:"destination"`
	VaultID        string                `json:"vaultId"`
	SequenceID     string                `json:"sequenceId"`
	EndUserID      string                `json:"endUserId,omitempty"`
	CountryCode    string                `json:"countryCode,omitempty"`    // ISO 3166-1 alpha-2
	TravelRuleData map[string]any        `json:"travelRuleData,omitempty"` // keys come from the travel-rule config
	SenderDetails  *CustodySenderDetails `json:"senderDetails,omitempty"`
}

// CustodyDestination is where a custody send goes. An INTERNAL send needs
// VaultID (the destination vault), and an EXTERNAL send needs Address, plus
// DestinationTag on memo networks (XRP, XLM, TON).
type CustodyDestination struct {
	Type           shared.CustodyDestinationType `json:"type"`
	Address        string                        `json:"address,omitempty"`
	DestinationTag string                        `json:"destinationTag,omitempty"`
	VaultID        string                        `json:"vaultId,omitempty"`
}

// CustodySenderDetails is the originator of a custody send for the travel
// rule. FirstName, LastName and Country (uppercase ISO 3166-1 alpha-2) are
// required whenever it is set.
type CustodySenderDetails struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Country   string `json:"country"`
	DOB       string `json:"dob,omitempty"` // YYYY-MM-DD, unlike the fiat MM/DD/YYYY
	IDNumber  string `json:"idNumber,omitempty"`
	IDType    string `json:"idType,omitempty"`
}

// sendField is a request field's JSON dotted path and its value.
type sendField struct {
	path  string
	value string
}

// validate returns every violation as a *shared.ValidationError joined with
// errors.Join, or nil. It checks presence, a positive amount, the destination
// type and each destination type's required fields (CD-39). Length bounds,
// the country pattern and the token format are left to the server.
func (p CustodySendCreateParams) validate() error {
	var violations []error
	violations = append(violations, emptyFieldViolations("is required",
		sendField{"token", p.Token},
		sendField{"vaultId", p.VaultID},
		sendField{"sequenceId", p.SequenceID},
	)...)
	if !p.Amount.IsPositive() {
		violations = append(violations, &shared.ValidationError{Field: "amount", Message: "must be greater than 0"})
	}
	violations = append(violations, request.EnumViolations("destination.type", p.Destination.Type,
		shared.CustodyDestinationTypeInternal, shared.CustodyDestinationTypeExternal, shared.CustodyDestinationTypeUSDBalance)...)
	violations = append(violations, p.destinationViolations()...)
	violations = append(violations, p.senderDetailsViolations()...)
	return errors.Join(violations...)
}

// destinationViolations reports the fields the destination type requires.
func (p CustodySendCreateParams) destinationViolations() []error {
	switch p.Destination.Type {
	case shared.CustodyDestinationTypeInternal:
		return emptyFieldViolations("is required for INTERNAL sends",
			sendField{"destination.vaultId", p.Destination.VaultID})
	case shared.CustodyDestinationTypeExternal:
		violations := emptyFieldViolations("is required for EXTERNAL sends",
			sendField{"destination.address", p.Destination.Address},
			sendField{"countryCode", p.CountryCode},
		)
		if len(p.TravelRuleData) == 0 {
			violations = append(violations, &shared.ValidationError{Field: "travelRuleData", Message: "is required for EXTERNAL sends"})
		}
		if p.SenderDetails == nil {
			violations = append(violations, &shared.ValidationError{Field: "senderDetails", Message: "is required for EXTERNAL sends"})
		}
		return violations
	case shared.CustodyDestinationTypeUSDBalance:
		if p.SenderDetails == nil {
			return []error{&shared.ValidationError{Field: "senderDetails", Message: "is required for USD_BALANCE sends"}}
		}
	}
	return nil
}

// senderDetailsViolations reports each empty required sender field when
// SenderDetails is set.
func (p CustodySendCreateParams) senderDetailsViolations() []error {
	if p.SenderDetails == nil {
		return nil
	}
	return emptyFieldViolations("is required",
		sendField{"senderDetails.firstName", p.SenderDetails.FirstName},
		sendField{"senderDetails.lastName", p.SenderDetails.LastName},
		sendField{"senderDetails.country", p.SenderDetails.Country},
	)
}

// emptyFieldViolations reports each field whose value is empty, with message
// as the violation message.
func emptyFieldViolations(message string, fields ...sendField) []error {
	var violations []error
	for _, field := range fields {
		if field.value == "" {
			violations = append(violations, &shared.ValidationError{Field: field.path, Message: message})
		}
	}
	return violations
}

// CreateSend sends crypto out of a vault with POST /business/sends
// (reference/create-send.md) and returns the created custody transaction.
//
// It validates params first (CD-39): every violation comes back as a
// *shared.ValidationError joined with errors.Join (match them with
// errors.As), and no request is sent then. An HTTP error returns
// *shared.APIError. EXTERNAL and USD_BALANCE sends fail server-side unless
// YellowCard's travel-rule setup is in place for the account.
//
// The SDK never retries the create and never generates SequenceID. After a
// timeout or a 5xx, look the send up with GetSend and its sequence ID before
// resubmitting (CD-37). The sandbox answered that lookup with 404 for a send
// that existed, so a 404 does not prove the send was never created. Resubmit
// only with the same SequenceID: the sandbox rejected a repeated sequenceId
// with HTTP 400 CustodyValidationError (shared.IsValidation) instead of
// sending twice, so a 400 on the resubmit can mean the first send went
// through (CD-37).
func (s *Service) CreateSend(ctx context.Context, params CustodySendCreateParams) (*shared.CustodyTransaction, error) {
	if err := params.validate(); err != nil {
		return nil, err
	}
	var transaction shared.CustodyTransaction
	if err := s.client.Post(ctx, pathSends, params, &transaction); err != nil {
		return nil, err
	}
	return &transaction, nil
}
