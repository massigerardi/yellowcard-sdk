package payments

import "github.com/ambulando/yellowcard-sdk/shared"

// nigerianSenderViolations applies the Nigerian retail sender rule from
// reference/submit-send-africa.md: sender.additionalIdType is "Required
// together with `additionalIdNumber` for Nigerian senders" and
// sender.additionalIdNumber is "Required for Nigerian senders" (CD-58). It
// reports each empty field when sender.country is exactly NG and customerType
// is retail or unset, and checks presence only, never the ID type value.
func (p SubmitParams) nigerianSenderViolations() []error {
	if p.Sender.Country != "NG" || (p.CustomerType != "" && p.CustomerType != shared.CustomerTypeRetail) {
		return nil
	}
	return emptyPayoutFieldViolations("is required for a retail sender with country NG",
		payoutField{"sender.additionalIdType", p.Sender.AdditionalIDType},
		payoutField{"sender.additionalIdNumber", p.Sender.AdditionalIDNumber},
	)
}
