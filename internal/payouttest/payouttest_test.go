package payouttest

import (
	"testing"

	"github.com/massigerardi/yellowcard-sdk/referencedata"
	"github.com/massigerardi/yellowcard-sdk/sandbox"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestPayoutSandboxBody_CarriesConfirmedFields(t *testing.T) {
	body := SandboxBody("seq-1", referencedata.Network{ID: "net-1", Code: referencedata.NetworkCode{Value: "FIRSTBANK"}})

	destination, _ := body["destination"].(map[string]any)
	sender, _ := body["sender"].(map[string]any)
	exact := []struct {
		name     string
		actual   any
		expected any
	}{
		{"sequenceId", body["sequenceId"], "seq-1"},
		{"reason", body["reason"], "bills"},
		{"destination.networkId", destination["networkId"], "net-1"},
		{"destination.accountBank", destination["accountBank"], "FIRSTBANK"},
		{"destination.accountType", destination["accountType"], "bank"},
		{"destination.accountNumber", destination["accountNumber"], sandbox.SuccessBankAccount},
		{"sender.additionalIdType", sender["additionalIdType"], "BVN"},
	}
	for _, field := range exact {
		if field.actual != field.expected {
			t.Errorf("%s = %v, want %v", field.name, field.actual, field.expected)
		}
	}

	if name, _ := destination["accountName"].(string); name == "" {
		t.Error("destination.accountName is empty")
	}
	for _, key := range []string{"name", "country", "phone", "address", "dob", "email", "idType", "idNumber"} {
		if value, _ := sender[key].(string); value == "" {
			t.Errorf("sender.%s is empty", key)
		}
	}
	if _, ok := body["amount"]; ok {
		t.Error("body has an amount key, want localAmount only")
	}
	if _, ok := body["localAmount"]; !ok {
		t.Error("body has no localAmount key")
	}
}

func TestPayoutPastApproval(t *testing.T) {
	cases := []struct {
		status shared.Status
		want   bool
	}{
		{shared.StatusProcess, true},
		{shared.StatusProcessing, true},
		{shared.StatusPending, true},
		{shared.StatusPendingLiquidity, true},
		{shared.StatusPendingProvider, true},
		{shared.StatusComplete, true},
		{shared.StatusPendingSettlement, true},
		{shared.StatusCreated, false},
		{shared.StatusPendingApproval, false},
		{shared.StatusDenied, false},
		{shared.StatusFailed, false},
		{shared.StatusExpired, false},
		{"", false},
	}
	for _, testCase := range cases {
		if got := PastApproval(testCase.status); got != testCase.want {
			t.Errorf("PastApproval(%q) = %t, want %t", testCase.status, got, testCase.want)
		}
	}
}
