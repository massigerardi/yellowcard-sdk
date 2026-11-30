package yellowcard

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/ambulando/yellowcard-sdk/sandbox"
)

func TestReceiveSubmitParams_Validate_Valid(t *testing.T) {
	momo := validReceiveSubmitParams()
	momo.ChannelType = ChannelTypeMomo
	momo.Source = ReceiveSource{AccountType: AccountTypeMomo, AccountNumber: sandbox.SuccessMomoNumber("234"), NetworkID: "20823163-f55c-4fa5-8cdb-d59c5289a137"}

	directSettlementFalse := validReceiveSubmitParams()
	directSettlementFalse.DirectSettlement = new(false)

	internalVault := validReceiveSubmitParams()
	internalVault.DirectSettlement = new(true)
	internalVault.SettlementInfo = &ReceiveSettlementInfo{CryptoCurrency: "USDT", CryptoNetwork: "TRC20", InternalVault: true}

	tests := []struct {
		name   string
		params ReceiveSubmitParams
	}{
		{"NG bank", validReceiveSubmitParams()},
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
	err := ReceiveSubmitParams{}.Validate()

	violations := flattenErrors(err)
	if len(violations) != 8 {
		t.Errorf("Validate() returned %d violations, want 8: %v", len(violations), err)
	}
	for _, violation := range violations {
		var validationErr *ValidationError
		if !errors.As(violation, &validationErr) {
			t.Errorf("violation %v is not a *ValidationError", violation)
		}
	}
	for _, field := range []string{"sequenceId", "channelType", "country", "currency", "customerType", "customerUID", "source.accountType", "amount"} {
		if !hasValidationError(err, field) {
			t.Errorf("Validate() = %v, want a *ValidationError for %q", err, field)
		}
	}
}

func TestReceiveSubmitParams_Validate_Rules(t *testing.T) {
	momoSource := func(params *ReceiveSubmitParams) {
		params.ChannelType = ChannelTypeMomo
		params.Source = ReceiveSource{AccountType: AccountTypeMomo, AccountNumber: sandbox.SuccessMomoNumber("234"), NetworkID: "20823163-f55c-4fa5-8cdb-d59c5289a137"}
	}
	directSettlement := func(params *ReceiveSubmitParams) {
		params.DirectSettlement = new(true)
		params.SettlementInfo = &ReceiveSettlementInfo{WalletAddress: sandbox.SuccessAddressTron, CryptoCurrency: "USDT", CryptoNetwork: "TRC20"}
	}

	tests := []struct {
		name      string
		mutate    func(params *ReceiveSubmitParams)
		wantField string // empty means valid
	}{
		{"both amounts", func(params *ReceiveSubmitParams) { params.Amount = &Amount{Decimal: decimal.NewFromInt(50)} }, "amount"},
		{"neither amount", func(params *ReceiveSubmitParams) { params.LocalAmount = nil }, "amount"},
		{"zero amount only", func(params *ReceiveSubmitParams) {
			params.Amount = &Amount{}
			params.LocalAmount = nil
		}, ""},
		{"momo without account number", func(params *ReceiveSubmitParams) {
			momoSource(params)
			params.Source.AccountNumber = ""
		}, "source.accountNumber"},
		{"momo without network", func(params *ReceiveSubmitParams) {
			momoSource(params)
			params.Source.NetworkID = ""
		}, "source.networkId"},
		{"redirectUrl ftp", func(params *ReceiveSubmitParams) { params.RedirectURL = "ftp://example.com" }, "redirectUrl"},
		{"redirectUrl without scheme", func(params *ReceiveSubmitParams) { params.RedirectURL = "example.com/return" }, "redirectUrl"},
		{"redirectUrl without host", func(params *ReceiveSubmitParams) { params.RedirectURL = "https://" }, "redirectUrl"},
		{"redirectUrl javascript", func(params *ReceiveSubmitParams) { params.RedirectURL = "javascript:alert(1)" }, "redirectUrl"},
		{"redirectUrl localhost with port", func(params *ReceiveSubmitParams) { params.RedirectURL = "http://localhost:8080/return" }, ""},
		{"redirectUrl with query", func(params *ReceiveSubmitParams) { params.RedirectURL = "https://example.com/r?a=1&b=2" }, ""},
		{"directSettlement without settlementInfo", func(params *ReceiveSubmitParams) {
			directSettlement(params)
			params.SettlementInfo = nil
		}, "settlementInfo"},
		{"settlementInfo without cryptoCurrency", func(params *ReceiveSubmitParams) {
			directSettlement(params)
			params.SettlementInfo.CryptoCurrency = ""
		}, "settlementInfo.cryptoCurrency"},
		{"settlementInfo without cryptoNetwork", func(params *ReceiveSubmitParams) {
			directSettlement(params)
			params.SettlementInfo.CryptoNetwork = ""
		}, "settlementInfo.cryptoNetwork"},
		{"settlementInfo without walletAddress", func(params *ReceiveSubmitParams) {
			directSettlement(params)
			params.SettlementInfo.WalletAddress = ""
		}, "settlementInfo.walletAddress"},
		{"settlementInfo to an external wallet", directSettlement, ""},
		{"channelType wrong case", func(params *ReceiveSubmitParams) { params.ChannelType = "Bank" }, "channelType"},
		{"customerType wrong case", func(params *ReceiveSubmitParams) { params.CustomerType = "Retail" }, "customerType"},
		{"source.accountType unknown", func(params *ReceiveSubmitParams) { params.Source.AccountType = "wallet" }, "source.accountType"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := validReceiveSubmitParams()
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
