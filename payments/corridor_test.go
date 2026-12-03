package payments

import (
	"testing"

	"github.com/ambulando/yellowcard-sdk/internal/testkit"
)

// TestPaymentSubmitParams_Validate_Corridor covers the Nigerian retail sender
// rule of reference/submit-send-africa.md ("Required for Nigerian senders",
// CD-58), which applies to payments and sends alike.
func TestPaymentSubmitParams_Validate_Corridor(t *testing.T) {
	withoutAdditionalID := func(params *SubmitParams) {
		params.Sender.AdditionalIDType = ""
		params.Sender.AdditionalIDNumber = ""
	}

	tests := []struct {
		name      string
		params    func() SubmitParams
		mutate    func(params *SubmitParams)
		wantField string // empty means valid
	}{
		{"submit-send-africa: NG retail without sender.additionalIdType", validSubmitParams, func(params *SubmitParams) { params.Sender.AdditionalIDType = "" }, "sender.additionalIdType"},
		{"submit-send-africa: NG retail without sender.additionalIdNumber", validSubmitParams, func(params *SubmitParams) { params.Sender.AdditionalIDNumber = "" }, "sender.additionalIdNumber"},
		{"submit-send-africa: NG unset customerType without sender.additionalIdType", validSubmitParams, func(params *SubmitParams) {
			params.CustomerType = ""
			params.Sender.AdditionalIDType = ""
		}, "sender.additionalIdType"},
		{"submit-send-africa: NG unset customerType without sender.additionalIdNumber", validSubmitParams, func(params *SubmitParams) {
			params.CustomerType = ""
			params.Sender.AdditionalIDNumber = ""
		}, "sender.additionalIdNumber"},
		{"submit-send-africa: NG retail with any additionalIdType value", validSubmitParams, func(params *SubmitParams) { params.Sender.AdditionalIDType = "PASSPORT" }, ""},
		{"submit-send-africa: GH retail without additional ID", validSubmitParams, func(params *SubmitParams) {
			withoutAdditionalID(params)
			params.Sender.Country = "GH"
		}, ""},
		{"submit-send-africa: lower-case ng retail without additional ID", validSubmitParams, func(params *SubmitParams) {
			withoutAdditionalID(params)
			params.Sender.Country = "ng"
		}, ""},
		{"submit-send-africa: NG institution without additional ID", institutionSubmitParams, func(params *SubmitParams) {
			withoutAdditionalID(params)
			params.Sender.Country = "NG"
		}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := tt.params()
			tt.mutate(&params)

			err := params.Validate()
			if tt.wantField == "" {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
				return
			}
			if violations := testkit.FlattenErrors(err); len(violations) != 1 {
				t.Errorf("Validate() returned %d violations, want 1: %v", len(violations), err)
			}
			if !testkit.HasValidationError(err, tt.wantField) {
				t.Errorf("Validate() = %v, want a *ValidationError for %q", err, tt.wantField)
			}
		})
	}
}

// TestPaymentSubmitParams_Validate_CorridorBothMissing checks that an NG
// retail sender with neither additional ID field gets one violation for each
// (reference/submit-send-africa.md, CD-58).
func TestPaymentSubmitParams_Validate_CorridorBothMissing(t *testing.T) {
	params := validSubmitParams()
	params.Sender.AdditionalIDType = ""
	params.Sender.AdditionalIDNumber = ""

	err := params.Validate()
	if violations := testkit.FlattenErrors(err); len(violations) != 2 {
		t.Errorf("Validate() returned %d violations, want 2: %v", len(violations), err)
	}
	for _, field := range []string{"sender.additionalIdType", "sender.additionalIdNumber"} {
		if !testkit.HasValidationError(err, field) {
			t.Errorf("Validate() = %v, want a *ValidationError for %q", err, field)
		}
	}
}
