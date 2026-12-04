package fees

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/payouttest"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/sandbox"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

var resolveBankAccountRoute = map[string]fakeserver.Route{
	"POST /business/details/bank": {Status: http.StatusOK, Fixture: "spec/resolve-bank-account.json"},
}

// validBankAccountResolveParams returns the spec example params.
func validBankAccountResolveParams() BankAccountResolveParams {
	return BankAccountResolveParams{
		AccountNumber: "0123456789",
		NetworkID:     "018f2c9a-3b7e-7c21-a9d4-2f6b1e8c0a55",
		AccountName:   "Chidi Okonkwo",
		AccountBank:   "FIRSTBANK",
	}
}

func TestFeesService_ResolveBankAccount(t *testing.T) {
	client, server := fakeserver.New(t, resolveBankAccountRoute)

	account, err := NewService(client).ResolveBankAccount(context.Background(), validBankAccountResolveParams())
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	const wantURI = "/business/details/bank"
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want POST %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
	body := decodeConfigBody(t, requests[0].Body)
	wantBody := map[string]any{
		"accountNumber": "0123456789",
		"networkId":     "018f2c9a-3b7e-7c21-a9d4-2f6b1e8c0a55",
		"accountName":   "Chidi Okonkwo",
		"accountBank":   "FIRSTBANK",
	}
	if !maps.Equal(body, wantBody) {
		t.Errorf("body = %v, want %v", body, wantBody)
	}

	want := BankAccount{AccountNumber: "0123456789", AccountName: "Chidi Okonkwo", AccountBank: "First Bank of Nigeria"}
	if *account != want {
		t.Errorf("account = %+v, want %+v", *account, want)
	}
}

func TestFeesService_ResolveBankAccount_SendsOnlyRequiredFields(t *testing.T) {
	client, server := fakeserver.New(t, resolveBankAccountRoute)
	params := BankAccountResolveParams{AccountNumber: "0123456789", NetworkID: "018f2c9a-3b7e-7c21-a9d4-2f6b1e8c0a55"}

	if _, err := NewService(client).ResolveBankAccount(context.Background(), params); err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	body := decodeConfigBody(t, requests[0].Body)
	wantBody := map[string]any{
		"accountNumber": "0123456789",
		"networkId":     "018f2c9a-3b7e-7c21-a9d4-2f6b1e8c0a55",
	}
	if !maps.Equal(body, wantBody) {
		t.Errorf("body = %v, want %v", body, wantBody)
	}
}

func TestFeesService_ResolveBankAccount_RequiresEveryField(t *testing.T) {
	missing := func(clear func(*BankAccountResolveParams)) BankAccountResolveParams {
		params := validBankAccountResolveParams()
		clear(&params)
		return params
	}
	tests := []struct {
		name       string
		params     BankAccountResolveParams
		wantFields []string
	}{
		{name: "all empty", params: BankAccountResolveParams{}, wantFields: []string{"accountNumber", "networkId"}},
		{name: "accountNumber empty", params: missing(func(p *BankAccountResolveParams) { p.AccountNumber = "" }), wantFields: []string{"accountNumber"}},
		{name: "networkId empty", params: missing(func(p *BankAccountResolveParams) { p.NetworkID = "" }), wantFields: []string{"networkId"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := fakeserver.New(t, resolveBankAccountRoute)

			account, err := NewService(client).ResolveBankAccount(context.Background(), tt.params)
			if account != nil {
				t.Errorf("account = %+v, want nil", account)
			}
			var validationErr *shared.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("errors.As(%v, *ValidationError) = false, want true", err)
			}
			if fields := validationFields(err); !slices.Equal(fields, tt.wantFields) {
				t.Errorf("ValidationError fields = %q, want %q", fields, tt.wantFields)
			}
			if requests := server.Recorded(); len(requests) != 0 {
				t.Errorf("recorded %d requests, want 0", len(requests))
			}
		})
	}
}

func TestFeesService_ResolveBankAccount_APIError(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		predicate func(error) bool
	}{
		{name: "400 validation", status: http.StatusBadRequest, predicate: shared.IsValidation},
		{name: "401 unauthorized", status: http.StatusUnauthorized, predicate: shared.IsUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := fakeserver.New(t, map[string]fakeserver.Route{
				"POST /business/details/bank": {Status: tt.status},
			})

			account, err := NewService(client).ResolveBankAccount(context.Background(), validBankAccountResolveParams())
			var apiErr *shared.APIError
			if !errors.As(err, &apiErr) || !tt.predicate(err) {
				t.Errorf("err = %v, want a matching *shared.APIError", err)
			}
			if account != nil {
				t.Errorf("account = %+v, want nil", account)
			}
		})
	}
}

// TestSandboxResolveBankAccount resolves the sandbox success and failure bank
// accounts on the first active NG bank network (FEE-03, CD-51). It is
// read-only. The account holder name is PII, so only its presence is logged.
func TestSandboxResolveBankAccount(t *testing.T) {
	client := sandboxtest.Client(t)
	network := payouttest.SandboxNetwork(t, client)
	service := NewService(client)

	t.Run("success", func(t *testing.T) {
		account, err := service.ResolveBankAccount(t.Context(), BankAccountResolveParams{
			AccountNumber: sandbox.SuccessBankAccount,
			NetworkID:     network.ID,
		})
		if err != nil {
			t.Fatalf("ResolveBankAccount(success account): %s", sandboxtest.ErrorSummary(err))
		}
		t.Logf("accountBank=%q accountName set=%t", account.AccountBank, account.AccountName != "")
		if account.AccountName == "" {
			t.Error("AccountName is empty, want the account holder")
		}
	})

	// The sandbox does not simulate an unresolvable account: it resolves the
	// failure account like any other (CD-51). The subtest asserts that observed
	// 200, so a sandbox change that starts failing it shows up here.
	t.Run("failure", func(t *testing.T) {
		account, err := service.ResolveBankAccount(t.Context(), BankAccountResolveParams{
			AccountNumber: sandbox.FailureBankAccount,
			NetworkID:     network.ID,
		})
		if err != nil {
			t.Fatalf("ResolveBankAccount(failure account): %s, want the observed 200 (CD-51)", sandboxtest.ErrorSummary(err))
		}
		t.Logf("failure account resolved with HTTP 200: accountBank=%q accountName set=%t", account.AccountBank, account.AccountName != "")
	})
}
