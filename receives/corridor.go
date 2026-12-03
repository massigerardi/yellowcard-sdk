package receives

import (
	"strings"

	"github.com/ambulando/yellowcard-sdk/shared"
)

// nigerianPayerViolations applies the Nigerian retail payer rule from
// reference/submit-receive-africa.md: "**Nigeria**: retail payers need
// `recipient.additionalIdType`/`additionalIdNumber`", each "Required for
// Nigerian payers (`country` NG) when `customerType` is `retail`" (CD-58). It
// reports each empty field when recipient.country is exactly NG and
// customerType is retail, and checks presence only, never the ID type value.
func (p SubmitParams) nigerianPayerViolations() []error {
	if p.Recipient.Country != "NG" || p.CustomerType != shared.CustomerTypeRetail {
		return nil
	}
	var violations []error
	if p.Recipient.AdditionalIDType == "" {
		violations = append(violations, &shared.ValidationError{Field: "recipient.additionalIdType", Message: "is required for a retail payer with country NG"})
	}
	if p.Recipient.AdditionalIDNumber == "" {
		violations = append(violations, &shared.ValidationError{Field: "recipient.additionalIdNumber", Message: "is required for a retail payer with country NG"})
	}
	return violations
}

// hostedCheckoutRedirectViolations applies the South Africa and Côte d'Ivoire
// rule from reference/submit-receive-africa.md: "**South Africa and Côte
// d'Ivoire**: `redirectUrl` is required (hosted checkout)" (CD-58). It reports
// an empty redirectUrl when country is exactly ZA or CI, for every channel
// type. A redirectUrl that is set is left to redirectURLViolations.
func (p SubmitParams) hostedCheckoutRedirectViolations() []error {
	if (p.Country != "ZA" && p.Country != "CI") || p.RedirectURL != "" {
		return nil
	}
	return []error{&shared.ValidationError{Field: "redirectUrl", Message: "is required when country is ZA or CI"}}
}

// momoNumberFormatViolations applies the momo source rule from
// reference/submit-receive-africa.md: source.accountNumber is "for `momo` the
// mobile-money number in international format (leading +)" (CD-58). It
// reports a momo account number that is set but has no leading +. An empty
// one is left to momoSourceViolations.
func (p SubmitParams) momoNumberFormatViolations() []error {
	if p.Source.AccountType != shared.AccountTypeMomo || p.Source.AccountNumber == "" || strings.HasPrefix(p.Source.AccountNumber, "+") {
		return nil
	}
	return []error{&shared.ValidationError{Field: "source.accountNumber", Message: "must be in international format with a leading + when source.accountType is momo"}}
}
