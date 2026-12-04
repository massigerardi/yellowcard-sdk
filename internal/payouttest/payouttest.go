// Package payouttest holds the payout test helpers that the payments and
// sends tests share: the sandbox payout body and network, the offline
// assertions, and the sandbox polling helpers. It does not import payments,
// so the payments package's own tests can use it.
package payouttest

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/transport"
	"github.com/massigerardi/yellowcard-sdk/referencedata"
	"github.com/massigerardi/yellowcard-sdk/sandbox"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// SandboxNetwork returns the first active NG bank network that has a
// single code, for sandbox tests that create a payout with Client.Do. The
// support confirmations derive the destination networkId from the network ID
// and accountBank from its code.
func SandboxNetwork(t *testing.T, client *transport.Client) referencedata.Network {
	t.Helper()
	networks, err := referencedata.NewService(client).ListNetworks(t.Context(), referencedata.NetworkListParams{Country: "NG"})
	if err != nil {
		t.Fatal(err)
	}
	for _, network := range networks {
		if network.Status == referencedata.NetworkStatusActive && network.AccountNumberType == referencedata.AccountNumberTypeBank && network.Code.Value != "" {
			return network
		}
	}
	t.Fatal("no active NG bank network with a single code")
	return referencedata.Network{}
}

// SandboxBody returns the JSON body of an NG bank payout for sandbox
// tests that create a payout with Client.Do instead of Submit, as proven by
// the Phase 4 sandbox probe. The sender values come from the Phase 3 sandbox
// receive body and the spec nigeriaBankTransfer example. The additional ID is
// the BVN, per the production rule for retail senders (D-15). The destination
// account number comes from the sandbox package. It sends localAmount and no
// amount.
func SandboxBody(sequenceID string, network referencedata.Network) map[string]any {
	return map[string]any{
		"sequenceId":   sequenceID,
		"channelType":  "bank",
		"country":      "NG",
		"currency":     "NGN",
		"localAmount":  16000,
		"reason":       "bills",
		"customerType": "retail",
		"customerUID":  "sdk-test",
		"sender": map[string]any{
			"name":               "Adaeze Okafor",
			"country":            "NG",
			"phone":              "+2348031234567",
			"email":              "adaeze.okafor@example.com",
			"address":            "14 Awolowo Road, Ikoyi, Lagos",
			"dob":                "05/14/1990",
			"idType":             "PASSPORT",
			"idNumber":           "A01234567",
			"additionalIdType":   "BVN",
			"additionalIdNumber": "22212345678",
		},
		"destination": map[string]any{
			"accountType":   "bank",
			"accountName":   "Chidi Okonkwo",
			"accountNumber": sandbox.SuccessBankAccount,
			"accountBank":   network.Code.Value,
			"networkId":     network.ID,
		},
	}
}

// PastApproval reports whether a payout status is past approval (D-09).
// Statuses are an open set (CD-10), so it lists the not-yet-approved and
// terminal-failure states instead of the successful ones.
func PastApproval(status shared.Status) bool {
	switch status {
	case shared.StatusCreated, shared.StatusPendingApproval, shared.StatusDenied, shared.StatusFailed, shared.StatusExpired, "":
		return false
	}
	return true
}

// AssertLookupGet checks that server recorded exactly one GET, at wantURI.
func AssertLookupGet(t *testing.T, server *fakeserver.Server, wantURI string) {
	t.Helper()
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

// DecodeSubmitBody decodes a recorded request body into a map, keeping
// numbers as json.Number so decimals are compared as text.
func DecodeSubmitBody(t *testing.T, body []byte) map[string]any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var decoded map[string]any
	if err := decoder.Decode(&decoded); err != nil {
		t.Fatalf("decode body %s: %v", body, err)
	}
	return decoded
}
