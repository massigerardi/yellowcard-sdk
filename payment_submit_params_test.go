package yellowcard

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/ambulando/yellowcard-sdk/sandbox"
)

// institutionPaymentSubmitParams returns validPaymentSubmitParams with an
// institution sender that sets only the fields an institution needs.
func institutionPaymentSubmitParams() PaymentSubmitParams {
	params := validPaymentSubmitParams()
	params.CustomerType = CustomerTypeInstitution
	params.Sender = PaymentSender{BusinessID: "RC-1234567", BusinessName: "Okafor Trading Ltd", Email: "finance@example.com"}
	return params
}

func TestPaymentSubmitParams_Validate_Valid(t *testing.T) {
	unsetCustomerType := validPaymentSubmitParams()
	unsetCustomerType.CustomerType = ""

	momo := validPaymentSubmitParams()
	momo.ChannelType = ChannelTypeMomo
	momo.Destination = PaymentDestination{AccountType: AccountTypeMomo, AccountName: "Chidi Okonkwo", AccountNumber: sandbox.SuccessMomoNumber("234"), NetworkID: "20823163-f55c-4fa5-8cdb-d59c5289a137"}

	tests := []struct {
		name   string
		params PaymentSubmitParams
	}{
		{"NG bank retail", validPaymentSubmitParams()},
		{"unset customerType", unsetCustomerType},
		{"institution", institutionPaymentSubmitParams()},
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
	err := PaymentSubmitParams{}.Validate()

	fields := []string{
		"sequenceId", "reason", "country", "currency", "channelType",
		"destination.accountType", "amount",
		"destination.accountNumber", "destination.accountName", "destination.networkId",
		"sender.name", "sender.country", "sender.phone", "sender.address", "sender.dob", "sender.email", "sender.idType", "sender.idNumber",
	}
	violations := flattenErrors(err)
	if len(violations) != len(fields) {
		t.Errorf("Validate() returned %d violations, want %d: %v", len(violations), len(fields), err)
	}
	for _, violation := range violations {
		var validationErr *ValidationError
		if !errors.As(violation, &validationErr) {
			t.Errorf("violation %v is not a *ValidationError", violation)
		}
	}
	for _, field := range fields {
		if !hasValidationError(err, field) {
			t.Errorf("Validate() = %v, want a *ValidationError for %q", err, field)
		}
	}
}

func TestPaymentSubmitParams_Validate_Rules(t *testing.T) {
	tests := []struct {
		name      string
		params    func() PaymentSubmitParams
		mutate    func(params *PaymentSubmitParams)
		wantField string // empty means valid
	}{
		{"both amounts", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Amount = &Amount{Decimal: decimal.NewFromInt(10)} }, "amount"},
		{"neither amount", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.LocalAmount = nil }, "amount"},
		{"zero amount only", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Amount, params.LocalAmount = &Amount{}, nil }, ""},
		{"empty destination.accountNumber", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Destination.AccountNumber = "" }, "destination.accountNumber"},
		{"empty destination.accountName", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Destination.AccountName = "" }, "destination.accountName"},
		{"empty destination.networkId", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Destination.NetworkID = "" }, "destination.networkId"},
		{"retail without sender.name", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Sender.Name = "" }, "sender.name"},
		{"retail without sender.country", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Sender.Country = "" }, "sender.country"},
		{"retail without sender.phone", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Sender.Phone = "" }, "sender.phone"},
		{"retail without sender.address", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Sender.Address = "" }, "sender.address"},
		{"retail without sender.dob", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Sender.DateOfBirth = "" }, "sender.dob"},
		{"retail without sender.email", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Sender.Email = "" }, "sender.email"},
		{"retail without sender.idType", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Sender.IDType = "" }, "sender.idType"},
		{"retail without sender.idNumber", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Sender.IDNumber = "" }, "sender.idNumber"},
		{"unset customerType without sender.dob", validPaymentSubmitParams, func(params *PaymentSubmitParams) {
			params.CustomerType = ""
			params.Sender.DateOfBirth = ""
		}, "sender.dob"},
		{"institution without sender.businessId", institutionPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Sender.BusinessID = "" }, "sender.businessId"},
		{"institution without sender.businessName", institutionPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Sender.BusinessName = "" }, "sender.businessName"},
		{"institution without sender.email", institutionPaymentSubmitParams, func(params *PaymentSubmitParams) { params.Sender.Email = "" }, "sender.email"},
		{"customerType Retail with no sender", validPaymentSubmitParams, func(params *PaymentSubmitParams) {
			params.CustomerType = "Retail"
			params.Sender = PaymentSender{}
		}, "customerType"},
		{"channelType Bank", validPaymentSubmitParams, func(params *PaymentSubmitParams) { params.ChannelType = "Bank" }, "channelType"},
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
			if violations := flattenErrors(err); len(violations) != 1 {
				t.Errorf("Validate() returned %d violations, want 1: %v", len(violations), err)
			}
			if !hasValidationError(err, tt.wantField) {
				t.Errorf("Validate() = %v, want a *ValidationError for %q", err, tt.wantField)
			}
		})
	}
}
