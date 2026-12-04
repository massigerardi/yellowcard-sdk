package receives

import (
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/sandbox"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// TestReceiveSubmitParams_Validate_Corridor covers the Africa corridor rules
// of reference/submit-receive-africa.md (CD-58): the Nigerian retail payer's
// additional ID, the ZA and CI redirectUrl, and the momo leading +. The cases
// labelled R-both, R-top, R-person and probe match the
// 075-corridor-sandbox-probe probes.
func TestReceiveSubmitParams_Validate_Corridor(t *testing.T) {
	withoutAdditionalID := func(params *SubmitParams) {
		params.Recipient.AdditionalIDType = ""
		params.Recipient.AdditionalIDNumber = ""
	}
	momoSource := func(accountNumber string) func(params *SubmitParams) {
		return func(params *SubmitParams) {
			params.ChannelType = shared.ChannelTypeMomo
			params.Source = Source{AccountType: shared.AccountTypeMomo, AccountNumber: accountNumber, NetworkID: "20823163-f55c-4fa5-8cdb-d59c5289a137"}
		}
	}

	tests := []struct {
		name       string
		mutate     func(params *SubmitParams)
		wantFields []string // empty means valid
	}{
		{"submit-receive-africa Nigeria: retail without recipient.additionalIdType", func(params *SubmitParams) { params.Recipient.AdditionalIDType = "" }, []string{"recipient.additionalIdType"}},
		{"submit-receive-africa Nigeria: retail without recipient.additionalIdNumber", func(params *SubmitParams) { params.Recipient.AdditionalIDNumber = "" }, []string{"recipient.additionalIdNumber"}},
		{"submit-receive-africa Nigeria: NG top-level, NG payer without additional ID (R-both)", withoutAdditionalID, []string{"recipient.additionalIdType", "recipient.additionalIdNumber"}},
		{"submit-receive-africa Nigeria: NG top-level, GH payer without additional ID (R-top)", func(params *SubmitParams) {
			withoutAdditionalID(params)
			params.Recipient.Country = "GH"
		}, nil},
		{"submit-receive-africa Nigeria: KE top-level, NG payer without additional ID (R-person)", func(params *SubmitParams) {
			withoutAdditionalID(params)
			params.Country, params.Currency = "KE", "KES"
		}, nil},
		{"submit-receive-africa Nigeria: NG institution without additional ID", func(params *SubmitParams) {
			withoutAdditionalID(params)
			params.CustomerType = shared.CustomerTypeInstitution
		}, nil},
		{"submit-receive-africa South Africa: ZA bank without redirectUrl (probe)", func(params *SubmitParams) { params.Country = "ZA" }, []string{"redirectUrl"}},
		{"submit-receive-africa Côte d'Ivoire: CI bank without redirectUrl (probe)", func(params *SubmitParams) { params.Country = "CI" }, nil},
		{"submit-receive-africa Côte d'Ivoire: CI momo without redirectUrl (probe)", func(params *SubmitParams) {
			momoSource(sandbox.SuccessMomoNumber("225"))(params)
			params.Country = "CI"
		}, []string{"redirectUrl"}},
		{"submit-receive-africa South Africa: ZA momo without redirectUrl", func(params *SubmitParams) {
			momoSource(sandbox.SuccessMomoNumber("27"))(params)
			params.Country = "ZA"
		}, []string{"redirectUrl"}},
		{"submit-receive-africa South Africa: ZA with redirectUrl", func(params *SubmitParams) {
			params.Country = "ZA"
			params.RedirectURL = "https://example.com/return"
		}, nil},
		{"submit-receive-africa South Africa: ZA with redirectUrl without scheme", func(params *SubmitParams) {
			params.Country = "ZA"
			params.RedirectURL = "example.com/return"
		}, []string{"redirectUrl"}},
		{"submit-receive-africa South Africa: lower-case za without redirectUrl", func(params *SubmitParams) { params.Country = "za" }, nil},
		{"submit-receive-africa: NG without redirectUrl", func(params *SubmitParams) {}, nil},
		{"submit-receive-africa momo: number without leading +", momoSource("2348031234567"), []string{"source.accountNumber"}},
		{"submit-receive-africa momo: sandbox number with leading +", momoSource(sandbox.SuccessMomoNumber("234")), nil},
		{"submit-receive-africa momo: empty number", momoSource(""), []string{"source.accountNumber"}},
		{"submit-receive-africa momo: bank source number without leading +", func(params *SubmitParams) { params.Source.AccountNumber = "2348031234567" }, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := validSubmitParams()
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
