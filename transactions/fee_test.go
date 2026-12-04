package transactions

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

var estimateSendFeeRoute = map[string]fakeserver.Route{
	"POST /business/sends/fee": {Status: http.StatusOK, Fixture: "spec/estimate-fee.json"},
}

func TestTransactionsService_EstimateSendFee(t *testing.T) {
	client, server := fakeserver.New(t, estimateSendFeeRoute)
	specAmount := amount("250.5")

	fee, err := NewService(client).EstimateSendFee(context.Background(), CustodySendFeeEstimateParams{Token: "USDT_TRC20", Amount: &specAmount})
	if err != nil {
		t.Fatal(err)
	}

	body := recordedFeeBody(t, server)
	if len(body) != 2 {
		t.Errorf("body = %v, want exactly token and amount", body)
	}
	assertBodyValue(t, body, "token", "USDT_TRC20")
	assertBodyValue(t, body, "amount", 250.5)

	if !fee.GasFee.Equal(amount("1.2").Decimal) {
		t.Errorf("GasFee = %s, want 1.2", fee.GasFee)
	}
	if fee.GasToken != "TRX" {
		t.Errorf("GasToken = %q, want %q", fee.GasToken, "TRX")
	}
}

func TestTransactionsService_EstimateSendFee_NilAmount(t *testing.T) {
	client, server := fakeserver.New(t, estimateSendFeeRoute)

	if _, err := NewService(client).EstimateSendFee(context.Background(), CustodySendFeeEstimateParams{Token: "USDT_TRC20"}); err != nil {
		t.Fatal(err)
	}

	body := recordedFeeBody(t, server)
	if len(body) != 1 {
		t.Errorf("body = %v, want exactly token", body)
	}
	assertBodyValue(t, body, "token", "USDT_TRC20")
}

// TestTransactionsService_EstimateSendFee_JSONTagsMatchSpec compares the
// fixture's keys with the CustodySendFee json tags exactly, since
// encoding/json matches keys case-insensitively.
func TestTransactionsService_EstimateSendFee_JSONTagsMatchSpec(t *testing.T) {
	data, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "estimate-fee.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fee map[string]any
	if err := json.Unmarshal(data, &fee); err != nil {
		t.Fatal(err)
	}
	testkit.CheckDocumentedKeys(t, reflect.TypeFor[CustodySendFee](), fee, "", nil)
}

func TestTransactionsService_EstimateSendFee_InvalidNeverSent(t *testing.T) {
	zero := amount("0")
	negative := amount("-1")
	cases := []struct {
		name       string
		params     CustodySendFeeEstimateParams
		wantFields []string
	}{
		{"empty params", CustodySendFeeEstimateParams{}, []string{"token"}},
		{"zero amount", CustodySendFeeEstimateParams{Token: "USDT_TRC20", Amount: &zero}, []string{"amount"}},
		{"negative amount", CustodySendFeeEstimateParams{Token: "USDT_TRC20", Amount: &negative}, []string{"amount"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			client, server := fakeserver.New(t, estimateSendFeeRoute)

			fee, err := NewService(client).EstimateSendFee(context.Background(), testCase.params)
			if fee != nil {
				t.Errorf("fee = %+v, want nil", fee)
			}
			var fields []string
			for _, violation := range testkit.FlattenErrors(err) {
				var validationErr *shared.ValidationError
				if !errors.As(violation, &validationErr) {
					t.Fatalf("errors.As(%v, *ValidationError) = false, want true", violation)
				}
				fields = append(fields, validationErr.Field)
			}
			if !slices.Equal(fields, testCase.wantFields) {
				t.Errorf("fields = %v, want %v", fields, testCase.wantFields)
			}
			if requests := server.Recorded(); len(requests) != 0 {
				t.Errorf("recorded %d requests, want 0", len(requests))
			}
		})
	}
}

func TestTransactionsService_EstimateSendFee_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"POST /business/sends/fee": {Status: http.StatusBadRequest},
	})

	fee, err := NewService(client).EstimateSendFee(context.Background(), CustodySendFeeEstimateParams{Token: "USDT_TRC20"})
	if !shared.IsValidation(err) {
		t.Errorf("IsValidation(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if fee != nil {
		t.Errorf("fee = %+v, want nil", fee)
	}
}

// recordedFeeBody checks that server recorded exactly one
// POST /business/sends/fee and returns its body decoded into a map.
func recordedFeeBody(t *testing.T, server *fakeserver.Server) map[string]any {
	t.Helper()
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != "/business/sends/fee" {
		t.Errorf("request = %s %s, want POST /business/sends/fee", requests[0].Method, requests[0].RequestURI)
	}
	var body map[string]any
	if err := json.Unmarshal(requests[0].Body, &body); err != nil {
		t.Fatalf("decode body %s: %v", requests[0].Body, err)
	}
	return body
}

// TestSandboxEstimateSendFee estimates the fee of a 1 USDT_TRC20 custody send
// against the sandbox (CTX-03). It is read-only, so it needs only
// YC_SANDBOX=1.
func TestSandboxEstimateSendFee(t *testing.T) {
	client := sandboxtest.Client(t)
	sendAmount := amount("1")

	fee, err := NewService(client).EstimateSendFee(t.Context(), CustodySendFeeEstimateParams{Token: "USDT_TRC20", Amount: &sendAmount})
	if err != nil {
		t.Fatalf("EstimateSendFee: %s", sandboxtest.ErrorSummary(err))
	}
	t.Logf("gasFee=%s gasToken=%q", fee.GasFee, fee.GasToken)
	if fee.GasToken == "" {
		t.Error("GasToken is empty, want the network's native asset")
	}
	if fee.GasFee.IsNegative() {
		t.Errorf("GasFee = %s, want not negative", fee.GasFee)
	}
}
