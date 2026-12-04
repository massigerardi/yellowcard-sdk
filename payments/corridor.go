package payments

import "github.com/massigerardi/yellowcard-sdk/shared"

// nigerianSenderViolations applies the Nigerian retail sender rule from
// reference/submit-send-africa.md: sender.additionalIdType is "Required
// together with `additionalIdNumber` for Nigerian senders" and
// sender.additionalIdNumber is "Required for Nigerian senders" (CD-58). It
// reports each empty field when country and sender.country are both exactly
// NG and customerType is retail or unset, and checks presence only, never the
// ID type value. The sandbox rejected the request without them only when both
// countries were NG, and accepted it when either one was another country.
func (p SubmitParams) nigerianSenderViolations() []error {
	if p.Country != "NG" || p.Sender.Country != "NG" || (p.CustomerType != "" && p.CustomerType != shared.CustomerTypeRetail) {
		return nil
	}
	return emptyPayoutFieldViolations("is required for a retail sender with country NG when country is NG",
		payoutField{"sender.additionalIdType", p.Sender.AdditionalIDType},
		payoutField{"sender.additionalIdNumber", p.Sender.AdditionalIDNumber},
	)
}
