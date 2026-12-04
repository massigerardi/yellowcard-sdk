package receives

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/sandbox"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestReceiveSubmitParams_Validate_Valid(t *testing.T) {
	momo := validSubmitParams()
	momo.ChannelType = shared.ChannelTypeMomo
	momo.Source = Source{AccountType: shared.AccountTypeMomo, AccountNumber: sandbox.SuccessMomoNumber("234"), NetworkID: "20823163-f55c-4fa5-8cdb-d59c5289a137"}

	directSettlementFalse := validSubmitParams()
	directSettlementFalse.DirectSettlement = new(false)

	internalVault := validSubmitParams()
	internalVault.DirectSettlement = new(true)
	internalVault.SettlementInfo = &SettlementInfo{CryptoCurrency: "USDT", CryptoNetwork: "TRC20", InternalVault: true}

	tests := []struct {
		name   string
		params SubmitParams
	}{
		{"NG bank", validSubmitParams()},
		{"momo", momo},
		{"directSettlement false without settlementInfo", directSettlementFalse},
		{"directSettlement true to an internal vault", internalVault},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.params.Validate(); err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestReceiveSubmitParams_Validate_EmptyParams(t *testing.T) {
	err := SubmitParams{}.Validate()

	violations := testkit.FlattenErrors(err)
	if len(violations) != 8 {
		t.Errorf("Validate() returned %d violations, want 8: %v", len(violations), err)
	}
	for _, violation := range violations {
		var validationErr *shared.ValidationError
		if !errors.As(violation, &validationErr) {
			t.Errorf("violation %v is not a *ValidationError", violation)
		}
	}
	for _, field := range []string{"sequenceId", "channelType", "country", "currency", "customerType", "customerUID", "source.accountType", "amount"} {
		if !testkit.HasValidationError(err, field) {
			t.Errorf("Validate() = %v, want a *ValidationError for %q", err, field)
		}
	}
}

func TestReceiveSubmitParams_Validate_Rules(t *testing.T) {
	momoSource := func(params *SubmitParams) {
		params.ChannelType = shared.ChannelTypeMomo
		params.Source = Source{AccountType: shared.AccountTypeMomo, AccountNumber: sandbox.SuccessMomoNumber("234"), NetworkID: "20823163-f55c-4fa5-8cdb-d59c5289a137"}
	}
	directSettlement := func(params *SubmitParams) {
		params.DirectSettlement = new(true)
		params.SettlementInfo = &SettlementInfo{WalletAddress: sandbox.SuccessAddressTron, CryptoCurrency: "USDT", CryptoNetwork: "TRC20"}
	}

	tests := []struct {
		name      string
		mutate    func(params *SubmitParams)
		wantField string // empty means valid
	}{
		{"both amounts", func(params *SubmitParams) { params.Amount = &shared.Amount{Decimal: decimal.NewFromInt(50)} }, "amount"},
		{"neither amount", func(params *SubmitParams) { params.LocalAmount = nil }, "amount"},
		{"zero amount only", func(params *SubmitParams) {
			params.Amount = &shared.Amount{}
			params.LocalAmount = nil
		}, ""},
		{"momo without account number", func(params *SubmitParams) {
			momoSource(params)
			params.Source.AccountNumber = ""
		}, "source.accountNumber"},
		{"momo without network", func(params *SubmitParams) {
			momoSource(params)
			params.Source.NetworkID = ""
		}, "source.networkId"},
		{"redirectUrl ftp", func(params *SubmitParams) { params.RedirectURL = "ftp://example.com" }, "redirectUrl"},
		{"redirectUrl without scheme", func(params *SubmitParams) { params.RedirectURL = "example.com/return" }, "redirectUrl"},
		{"redirectUrl without host", func(params *SubmitParams) { params.RedirectURL = "https://" }, "redirectUrl"},
		{"redirectUrl javascript", func(params *SubmitParams) { params.RedirectURL = "javascript:alert(1)" }, "redirectUrl"},
		{"redirectUrl localhost with port", func(params *SubmitParams) { params.RedirectURL = "http://localhost:8080/return" }, ""},
		{"redirectUrl with query", func(params *SubmitParams) { params.RedirectURL = "https://example.com/r?a=1&b=2" }, ""},
		{"directSettlement without settlementInfo", func(params *SubmitParams) {
			directSettlement(params)
			params.SettlementInfo = nil
		}, "settlementInfo"},
		{"settlementInfo without cryptoCurrency", func(params *SubmitParams) {
			directSettlement(params)
			params.SettlementInfo.CryptoCurrency = ""
		}, "settlementInfo.cryptoCurrency"},
		{"settlementInfo without cryptoNetwork", func(params *SubmitParams) {
			directSettlement(params)
			params.SettlementInfo.CryptoNetwork = ""
		}, "settlementInfo.cryptoNetwork"},
		{"settlementInfo without walletAddress", func(params *SubmitParams) {
			directSettlement(params)
			params.SettlementInfo.WalletAddress = ""
		}, "settlementInfo.walletAddress"},
		{"settlementInfo to an external wallet", directSettlement, ""},
		{"channelType wrong case", func(params *SubmitParams) { params.ChannelType = "Bank" }, "channelType"},
		{"customerType wrong case", func(params *SubmitParams) { params.CustomerType = "Retail" }, "customerType"},
		{"source.accountType unknown", func(params *SubmitParams) { params.Source.AccountType = "wallet" }, "source.accountType"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := validSubmitParams()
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
