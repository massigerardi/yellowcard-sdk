package yellowcard

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/ambulando/yellowcard-sdk/sandbox"
)

func TestPaymentsService_WiredOnClient(t *testing.T) {
	client, err := New("api-key", "secret-key")
	if err != nil {
		t.Fatal(err)
	}
	if client.Payments == nil {
		t.Fatal("Payments is nil")
	}
	checkPayoutCoreWiring(t, client, client.Payments.core,
		"/business/payments", "/business/payments/sequence-id/", "/business/payments/")
}

func TestSendsService_WiredOnClient(t *testing.T) {
	client, err := New("api-key", "secret-key")
	if err != nil {
		t.Fatal(err)
	}
	if client.Sends == nil {
		t.Fatal("Sends is nil")
	}
	checkPayoutCoreWiring(t, client, client.Sends.core,
		"/business/send", "/business/send/sequence-id/", "/business/sends/")
}

// checkPayoutCoreWiring fails the test unless core shares the client's
// httpClient and holds exactly the three given path roots.
func checkPayoutCoreWiring(t *testing.T, client *Client, core payoutCore, basePath, sequenceIDPath, listPath string) {
	t.Helper()
	if core.client != client.http {
		t.Error("core does not share the client's httpClient")
	}
	paths := []struct {
		name     string
		actual   string
		expected string
	}{
		{"basePath", core.basePath, basePath},
		{"sequenceIDPath", core.sequenceIDPath, sequenceIDPath},
		{"listPath", core.listPath, listPath},
	}
	for _, path := range paths {
		if path.actual != path.expected {
			t.Errorf("%s = %q, want %q", path.name, path.actual, path.expected)
		}
	}
}

// payoutCores returns the payments and sends cores of client, keyed by
// service name.
func payoutCores(client *Client) map[string]payoutCore {
	return map[string]payoutCore{"payments": client.Payments.core, "sends": client.Sends.core}
}

func TestPayoutCore_ActionSendsBodylessSignedPost(t *testing.T) {
	routes := map[string]string{
		"payments": "/business/payments/a%2Fb%20c%3Fd/accept",
		"sends":    "/business/send/a%2Fb%20c%3Fd/accept",
	}
	for name, wantURI := range routes {
		t.Run(name, func(t *testing.T) {
			client, server := newFakeServer(t, map[string]fakeRoute{
				"POST " + wantURI: {status: http.StatusOK, fixture: "spec/get-send.json"},
			})

			payment, err := payoutCores(client)[name].postAction(context.Background(), "a/b c?d", "accept")
			if err != nil {
				t.Fatal(err)
			}

			if payment.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
				t.Errorf("ID = %q, want %q", payment.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
			}
			if payment.SequenceID != "INV-2026-00042" {
				t.Errorf("SequenceID = %q, want %q", payment.SequenceID, "INV-2026-00042")
			}
			if payment.Status != StatusComplete {
				t.Errorf("Status = %q, want %q", payment.Status, StatusComplete)
			}
			if !payment.Amount.Equal(decimal.NewFromInt(100)) {
				t.Errorf("Amount = %s, want 100", payment.Amount)
			}

			requests := server.recorded()
			if len(requests) != 1 {
				t.Fatalf("recorded %d requests, want 1", len(requests))
			}
			if requests[0].Method != http.MethodPost || requests[0].RequestURI != wantURI {
				t.Errorf("request = %s %s, want POST %s", requests[0].Method, requests[0].RequestURI, wantURI)
			}
			if len(requests[0].Body) != 0 {
				t.Errorf("body = %q, want empty", requests[0].Body)
			}
			if contentType := requests[0].Header.Get("Content-Type"); contentType != "" {
				t.Errorf("Content-Type = %q, want none", contentType)
			}
		})
	}
}

func TestPayoutCore_ActionRejectsUnsafeID(t *testing.T) {
	for _, name := range []string{"payments", "sends"} {
		for _, id := range []string{"", ".", ".."} {
			t.Run(name+"/"+id, func(t *testing.T) {
				client, server := newFakeServer(t, map[string]fakeRoute{})

				payment, err := payoutCores(client)[name].postAction(context.Background(), id, "accept")
				if payment != nil {
					t.Error("payment is not nil")
				}
				var validationErr *ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("err = %v, want *ValidationError", err)
				}
				if validationErr.Field != "id" {
					t.Errorf("Field = %q, want %q", validationErr.Field, "id")
				}
				if requests := server.recorded(); len(requests) != 0 {
					t.Errorf("recorded %d requests, want 0", len(requests))
				}
			})
		}
	}
}

func TestPayoutServices_FormattersHideCredentials(t *testing.T) {
	client, err := New(redactTestAPIKey, redactTestSecretKey, WithBaseURL("https://api.yellowcard.io"))
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]any{
		"*PaymentsService": client.Payments,
		"PaymentsService":  *client.Payments,
		"*SendsService":    client.Sends,
		"SendsService":     *client.Sends,
	}
	for name, value := range values {
		for formatter, output := range redactionOutputs(value) {
			if strings.Contains(output, "SENTINEL") {
				t.Errorf("%s output of %s contains a credential", formatter, name)
			}
		}
	}
}

// sandboxPayoutNetwork returns the first active NG bank network that has a
// single code, for sandbox tests that create a payout with Client.Do. The
// support confirmations derive the destination networkId from the network ID
// and accountBank from its code.
func sandboxPayoutNetwork(t *testing.T, client *Client) Network {
	t.Helper()
	networks, err := client.ReferenceData.ListNetworks(t.Context(), NetworkListParams{Country: "NG"})
	if err != nil {
		t.Fatal(err)
	}
	for _, network := range networks {
		if network.Status == NetworkStatusActive && network.AccountNumberType == AccountNumberTypeBank && network.Code.Value != "" {
			return network
		}
	}
	t.Fatal("no active NG bank network with a single code")
	return Network{}
}

// sandboxPayoutBody returns the JSON body of an NG bank payout for sandbox
// tests that create a payout with Client.Do instead of Submit, as proven by
// the Phase 4 sandbox probe. The sender values come from the Phase 3 sandbox
// receive body and the spec nigeriaBankTransfer example. The additional ID is
// the BVN, per the production rule for retail senders (D-15). The destination
// account number comes from the sandbox package. It sends localAmount and no
// amount.
func sandboxPayoutBody(sequenceID string, network Network) map[string]any {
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

func TestPayoutSandboxBody_CarriesConfirmedFields(t *testing.T) {
	body := sandboxPayoutBody("seq-1", Network{ID: "net-1", Code: NetworkCode{Value: "FIRSTBANK"}})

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
