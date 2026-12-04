package payments

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

const paymentsFailPendingLiquidityURI = "/business/payments/ba7d68a4-9fab-51f7-b56c-985d335bd709/fail-pending-liquidity"

func TestPaymentsService_FailPendingLiquidity(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"POST " + paymentsFailPendingLiquidityURI: {Status: http.StatusOK, Fixture: "spec/fail-pending-liquidity-send.json"},
	})

	payment, err := NewService(client).FailPendingLiquidity(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if err != nil {
		t.Fatal(err)
	}

	if payment.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" || payment.Status != shared.StatusComplete {
		t.Errorf("ID=%q Status=%q, want %q and %q", payment.ID, payment.Status, "ba7d68a4-9fab-51f7-b56c-985d335bd709", shared.StatusComplete)
	}
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != paymentsFailPendingLiquidityURI {
		t.Errorf("request = %s %s, want POST %s", requests[0].Method, requests[0].RequestURI, paymentsFailPendingLiquidityURI)
	}
	if len(requests[0].Body) != 0 {
		t.Errorf("body = %q, want empty", requests[0].Body)
	}
	if contentType := requests[0].Header.Get("Content-Type"); contentType != "" {
		t.Errorf("Content-Type = %q, want none", contentType)
	}
}

// TestPaymentsService_FailPendingLiquidityInvalidState uses
// spec/send-invalid-state.json, which is assembled from the errors guide (code
// PaymentInvalidState, 400, "Payment is in an invalid state for the requested
// operation") in the 400 envelope shape of the reference pages, because no
// payout page documents the code.
func TestPaymentsService_FailPendingLiquidityInvalidState(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"POST " + paymentsFailPendingLiquidityURI: {Status: http.StatusBadRequest, Fixture: "spec/send-invalid-state.json"},
	})

	payment, err := NewService(client).FailPendingLiquidity(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if payment != nil {
		t.Errorf("payment is not nil, want nil")
	}
	if !shared.IsInvalidState(err) {
		t.Errorf("IsInvalidState(%v) = false, want true", err)
	}
	if !shared.IsValidation(err) {
		t.Errorf("IsValidation(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Code != "PaymentInvalidState" {
		t.Errorf("StatusCode=%d Code=%q, want 400 and %q", apiErr.StatusCode, apiErr.Code, "PaymentInvalidState")
	}
}

func TestPaymentsService_FailPendingLiquidityRejectsUnsafeID(t *testing.T) {
	for _, id := range []string{"", ".", ".."} {
		t.Run(id, func(t *testing.T) {
			client, server := fakeserver.New(t, map[string]fakeserver.Route{})

			payment, err := NewService(client).FailPendingLiquidity(context.Background(), id)
			if payment != nil {
				t.Errorf("payment is not nil, want nil")
			}
			var validationErr *shared.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("err = %v, want *ValidationError", err)
			}
			if validationErr.Field != "id" {
				t.Errorf("Field = %q, want %q", validationErr.Field, "id")
			}
			if requests := server.Recorded(); len(requests) != 0 {
				t.Errorf("recorded %d requests, want 0", len(requests))
			}
		})
	}
}
