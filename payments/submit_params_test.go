package payments

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/sandbox"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// institutionSubmitParams returns validSubmitParams with an
// institution sender that sets only the fields an institution needs.
func institutionSubmitParams() SubmitParams {
	params := validSubmitParams()
	params.CustomerType = shared.CustomerTypeInstitution
	params.Sender = Sender{BusinessID: "RC-1234567", BusinessName: "Okafor Trading Ltd", Email: "finance@example.com"}
	return params
}

func TestPaymentSubmitParams_Validate_Valid(t *testing.T) {
	unsetCustomerType := validSubmitParams()
	unsetCustomerType.CustomerType = ""

	momo := validSubmitParams()
	momo.ChannelType = shared.ChannelTypeMomo
	momo.Destination = Destination{AccountType: shared.AccountTypeMomo, AccountName: "Chidi Okonkwo", AccountNumber: sandbox.SuccessMomoNumber("234"), NetworkID: "20823163-f55c-4fa5-8cdb-d59c5289a137"}

	tests := []struct {
		name   string
		params SubmitParams
	}{
		{"NG bank retail", validSubmitParams()},
		{"unset customerType", unsetCustomerType},
		{"institution", institutionSubmitParams()},
		{"momo", momo},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.params.Validate(); err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestPaymentSubmitParams_Validate_EmptyParams(t *testing.T) {
	err := SubmitParams{}.Validate()

	fields := []string{
		"sequenceId", "reason", "country", "currency", "channelType",
		"destination.accountType", "amount",
		"destination.accountNumber", "destination.accountName", "destination.networkId",
		"sender.name", "sender.country", "sender.phone", "sender.address", "sender.dob", "sender.email", "sender.idType", "sender.idNumber",
	}
	violations := testkit.FlattenErrors(err)
	if len(violations) != len(fields) {
		t.Errorf("Validate() returned %d violations, want %d: %v", len(violations), len(fields), err)
	}
	for _, violation := range violations {
		var validationErr *shared.ValidationError
		if !errors.As(violation, &validationErr) {
			t.Errorf("violation %v is not a *ValidationError", violation)
		}
	}
	for _, field := range fields {
		if !testkit.HasValidationError(err, field) {
			t.Errorf("Validate() = %v, want a *ValidationError for %q", err, field)
		}
	}
}

func TestPaymentSubmitParams_Validate_Rules(t *testing.T) {
	tests := []struct {
		name      string
		params    func() SubmitParams
		mutate    func(params *SubmitParams)
		wantField string // empty means valid
	}{
		{"both amounts", validSubmitParams, func(params *SubmitParams) { params.Amount = &shared.Amount{Decimal: decimal.NewFromInt(10)} }, "amount"},
		{"neither amount", validSubmitParams, func(params *SubmitParams) { params.LocalAmount = nil }, "amount"},
		{"zero amount only", validSubmitParams, func(params *SubmitParams) { params.Amount, params.LocalAmount = &shared.Amount{}, nil }, ""},
		{"empty destination.accountNumber", validSubmitParams, func(params *SubmitParams) { params.Destination.AccountNumber = "" }, "destination.accountNumber"},
		{"empty destination.accountName", validSubmitParams, func(params *SubmitParams) { params.Destination.AccountName = "" }, "destination.accountName"},
		{"empty destination.networkId", validSubmitParams, func(params *SubmitParams) { params.Destination.NetworkID = "" }, "destination.networkId"},
		{"retail without sender.name", validSubmitParams, func(params *SubmitParams) { params.Sender.Name = "" }, "sender.name"},
		{"retail without sender.country", validSubmitParams, func(params *SubmitParams) { params.Sender.Country = "" }, "sender.country"},
		{"retail without sender.phone", validSubmitParams, func(params *SubmitParams) { params.Sender.Phone = "" }, "sender.phone"},
		{"retail without sender.address", validSubmitParams, func(params *SubmitParams) { params.Sender.Address = "" }, "sender.address"},
		{"retail without sender.dob", validSubmitParams, func(params *SubmitParams) { params.Sender.DateOfBirth = "" }, "sender.dob"},
		{"retail without sender.email", validSubmitParams, func(params *SubmitParams) { params.Sender.Email = "" }, "sender.email"},
		{"retail without sender.idType", validSubmitParams, func(params *SubmitParams) { params.Sender.IDType = "" }, "sender.idType"},
		{"retail without sender.idNumber", validSubmitParams, func(params *SubmitParams) { params.Sender.IDNumber = "" }, "sender.idNumber"},
		{"unset customerType without sender.dob", validSubmitParams, func(params *SubmitParams) {
			params.CustomerType = ""
			params.Sender.DateOfBirth = ""
		}, "sender.dob"},
		{"institution without sender.businessId", institutionSubmitParams, func(params *SubmitParams) { params.Sender.BusinessID = "" }, "sender.businessId"},
		{"institution without sender.businessName", institutionSubmitParams, func(params *SubmitParams) { params.Sender.BusinessName = "" }, "sender.businessName"},
		{"institution without sender.email", institutionSubmitParams, func(params *SubmitParams) { params.Sender.Email = "" }, "sender.email"},
		{"customerType Retail with no sender", validSubmitParams, func(params *SubmitParams) {
			params.CustomerType = "Retail"
			params.Sender = Sender{}
		}, "customerType"},
		{"channelType Bank", validSubmitParams, func(params *SubmitParams) { params.ChannelType = "Bank" }, "channelType"},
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
