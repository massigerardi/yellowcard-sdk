package fees

import (
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
)

func TestRedact_BankAccountResolveParamsFormatters(t *testing.T) {
	params := BankAccountResolveParams{
		AccountNumber: "account-number-SENTINEL",
		NetworkID:     "network-visible",
		AccountName:   "account-name-SENTINEL",
		AccountBank:   "bank-visible",
	}
	testkit.AssertMasked(t, params, "network-visible", "bank-visible")
}

func TestRedact_BankAccountFormatters(t *testing.T) {
	account := BankAccount{
		AccountNumber: "account-number-SENTINEL",
		AccountName:   "account-name-SENTINEL",
		AccountBank:   "bank-visible",
	}
	testkit.AssertMasked(t, account, "bank-visible")
}
