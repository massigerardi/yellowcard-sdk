package payments

import (
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
)

// TestPaymentSubmitParams_Validate_Corridor covers the Nigerian retail sender
// rule of reference/submit-send-africa.md ("Required for Nigerian senders",
// CD-58), which applies to payments and sends alike. The cases labelled
// P-both, P-top and P-person match the 075-corridor-sandbox-probe probes.
func TestPaymentSubmitParams_Validate_Corridor(t *testing.T) {
	withoutAdditionalID := func(params *SubmitParams) {
		params.Sender.AdditionalIDType = ""
		params.Sender.AdditionalIDNumber = ""
	}

	tests := []struct {
		name       string
		params     func() SubmitParams
		mutate     func(params *SubmitParams)
		wantFields []string // empty means valid
	}{
		{"submit-send-africa: NG retail without sender.additionalIdType", validSubmitParams, func(params *SubmitParams) { params.Sender.AdditionalIDType = "" }, []string{"sender.additionalIdType"}},
		{"submit-send-africa: NG retail without sender.additionalIdNumber", validSubmitParams, func(params *SubmitParams) { params.Sender.AdditionalIDNumber = "" }, []string{"sender.additionalIdNumber"}},
		{"submit-send-africa: NG unset customerType without sender.additionalIdType", validSubmitParams, func(params *SubmitParams) {
			params.CustomerType = ""
			params.Sender.AdditionalIDType = ""
		}, []string{"sender.additionalIdType"}},
		{"submit-send-africa: NG unset customerType without sender.additionalIdNumber", validSubmitParams, func(params *SubmitParams) {
			params.CustomerType = ""
			params.Sender.AdditionalIDNumber = ""
		}, []string{"sender.additionalIdNumber"}},
		{"submit-send-africa: NG retail with any additionalIdType value", validSubmitParams, func(params *SubmitParams) { params.Sender.AdditionalIDType = "PASSPORT" }, nil},
		{"submit-send-africa: NG top-level, NG sender without additional ID (P-both)", validSubmitParams, withoutAdditionalID, []string{"sender.additionalIdType", "sender.additionalIdNumber"}},
		{"submit-send-africa: NG top-level, GH sender without additional ID (P-top)", validSubmitParams, func(params *SubmitParams) {
			withoutAdditionalID(params)
			params.Sender.Country = "GH"
		}, nil},
		{"submit-send-africa: KE top-level, NG sender without additional ID (P-person)", validSubmitParams, func(params *SubmitParams) {
			withoutAdditionalID(params)
			params.Country, params.Currency = "KE", "KES"
		}, nil},
		{"submit-send-africa: lower-case ng retail without additional ID", validSubmitParams, func(params *SubmitParams) {
			withoutAdditionalID(params)
			params.Sender.Country = "ng"
		}, nil},
		{"submit-send-africa: NG institution without additional ID", institutionSubmitParams, func(params *SubmitParams) {
			withoutAdditionalID(params)
			params.Sender.Country = "NG"
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := tt.params()
			tt.mutate(&params)

			err := params.Validate()
			if len(tt.wantFields) == 0 {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
				return
			}
			if violations := testkit.FlattenErrors(err); len(violations) != len(tt.wantFields) {
				t.Errorf("Validate() returned %d violations, want %d: %v", len(violations), len(tt.wantFields), err)
			}
			for _, field := range tt.wantFields {
				if !testkit.HasValidationError(err, field) {
					t.Errorf("Validate() = %v, want a *ValidationError for %q", err, field)
				}
			}
		})
	}
}
