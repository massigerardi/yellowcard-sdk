package receives

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/sandbox"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

const cancelRefundReceiveID = "1239227d-f33a-4d7a-8520-0a0cf41988fb"

func TestReceivesService_Cancel(t *testing.T) {
	const wantURI = "/business/receive/1239227d-f33a-4d7a-8520-0a0cf41988fb/cancel"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"POST " + wantURI: {Status: http.StatusOK, Fixture: "spec/cancel-receive.json"},
	})

	collection, err := NewService(client).Cancel(context.Background(), cancelRefundReceiveID)
	if err != nil {
		t.Fatal(err)
	}

	if collection.ID != cancelRefundReceiveID || collection.Status != shared.StatusPending {
		t.Errorf("ID=%q Status=%q, want %q and %q", collection.ID, collection.Status, cancelRefundReceiveID, shared.StatusPending)
	}
	assertCancelRefundBodylessPost(t, server, wantURI)
}

func TestReceivesService_Refund(t *testing.T) {
	const wantURI = "/business/receive/1239227d-f33a-4d7a-8520-0a0cf41988fb/refund"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"POST " + wantURI: {Status: http.StatusOK, Fixture: "spec/refund-receive.json"},
	})

	collection, err := NewService(client).Refund(context.Background(), cancelRefundReceiveID)
	if err != nil {
		t.Fatal(err)
	}

	if collection.ID != cancelRefundReceiveID || collection.Status != shared.StatusPending {
		t.Errorf("ID=%q Status=%q, want %q and %q", collection.ID, collection.Status, cancelRefundReceiveID, shared.StatusPending)
	}
	assertCancelRefundBodylessPost(t, server, wantURI)
}

// TestReceivesService_CancelInvalidState uses spec/receive-invalid-state.json,
// which is assembled from the errors guide (code PaymentInvalidState, 400,
// "Payment is in an invalid state for the requested operation") in the 400
// envelope shape of the reference pages, because no receive page documents
// the code.
func TestReceivesService_CancelInvalidState(t *testing.T) {
	const wantURI = "/business/receive/1239227d-f33a-4d7a-8520-0a0cf41988fb/cancel"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"POST " + wantURI: {Status: http.StatusBadRequest, Fixture: "spec/receive-invalid-state.json"},
	})

	collection, err := NewService(client).Cancel(context.Background(), cancelRefundReceiveID)
	assertCancelRefundInvalidState(t, collection, err)
	assertCancelRefundBodylessPost(t, server, wantURI)
}

// TestReceivesService_RefundInvalidState uses spec/receive-invalid-state.json,
// which is assembled from the errors guide (code PaymentInvalidState, 400,
// "Payment is in an invalid state for the requested operation") in the 400
// envelope shape of the reference pages, because no receive page documents
// the code.
func TestReceivesService_RefundInvalidState(t *testing.T) {
	const wantURI = "/business/receive/1239227d-f33a-4d7a-8520-0a0cf41988fb/refund"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"POST " + wantURI: {Status: http.StatusBadRequest, Fixture: "spec/receive-invalid-state.json"},
	})

	collection, err := NewService(client).Refund(context.Background(), cancelRefundReceiveID)
	assertCancelRefundInvalidState(t, collection, err)
	assertCancelRefundBodylessPost(t, server, wantURI)
}

func TestReceivesService_CancelRefundRejectUnsafeID(t *testing.T) {
	methods := []struct {
		name string
		call func(*Service, context.Context, string) (*Collection, error)
	}{
		{"Cancel", (*Service).Cancel},
		{"Refund", (*Service).Refund},
	}
	for _, method := range methods {
		for _, id := range []string{"", ".", ".."} {
			t.Run(method.name+"/"+id, func(t *testing.T) {
				client, server := fakeserver.New(t, map[string]fakeserver.Route{})

				collection, err := method.call(NewService(client), context.Background(), id)
				if collection != nil {
					t.Errorf("collection is not nil, want nil")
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
}

// assertCancelRefundBodylessPost checks that server recorded exactly one POST,
// at wantURI, with no body and no Content-Type (CD-2).
func assertCancelRefundBodylessPost(t *testing.T, server *fakeserver.Server, wantURI string) {
	t.Helper()
	requests := server.Recorded()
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
}

// assertCancelRefundInvalidState checks that a Cancel or Refund call returned
// no collection and a 400 PaymentInvalidState *APIError that matches both
// IsInvalidState and IsValidation.
func assertCancelRefundInvalidState(t *testing.T, collection *Collection, err error) {
	t.Helper()
	if collection != nil {
		t.Errorf("collection is not nil, want nil")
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

// TestSandboxReceiveInvalidState submits a receive that waits in
// pending_approval, a state in which neither cancel nor refund is allowed,
// and requires IsInvalidState on each (CD-15). It changes state, and denies
// each receive afterwards. It logs only IDs, statuses, StatusCode and Code.
func TestSandboxReceiveInvalidState(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	actions := []struct {
		name string
		call func(context.Context, string) (*Collection, error)
	}{
		{"CancelPendingApproval", NewService(client).Cancel},
		{"RefundPendingApproval", NewService(client).Refund},
	}
	for _, action := range actions {
		t.Run(action.name, func(t *testing.T) {
			submitted, err := NewService(client).Submit(t.Context(), sandboxSubmitParams(t, "Ada Okafor"))
			if err != nil {
				t.Fatalf("Submit: %v", err)
			}
			t.Logf("submitted: ID=%s SequenceID=%s Status=%s", submitted.ID, submitted.SequenceID, submitted.Status)

			_, err = action.call(t.Context(), submitted.ID)
			var apiErr *shared.APIError
			if errors.As(err, &apiErr) {
				t.Logf("%s: StatusCode=%d Code=%s", action.name, apiErr.StatusCode, apiErr.Code)
			}
			if !shared.IsInvalidState(err) {
				t.Errorf("%s: IsInvalidState = false, err = %v", action.name, err)
			}

			if _, err := NewService(client).postReceiveAction(t.Context(), submitted.ID, "deny"); err != nil {
				t.Logf("tidy-up deny of %s failed: %v", submitted.ID, err)
			}
		})
	}
}

// TestSandboxRefundReceive submits a receive whose payer name carries
// sandbox.RefundSuccessMarker, accepts it, polls Get every 5s for up to 150s
// until it is complete, then refunds it. It skips when the receive is not
// complete in time. It changes state and logs only IDs and statuses.
func TestSandboxRefundReceive(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	submitted, err := NewService(client).Submit(t.Context(), sandboxSubmitParams(t, "Ada "+sandbox.RefundSuccessMarker+" Okafor"))
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	id := submitted.ID
	t.Logf("submitted: ID=%s SequenceID=%s Status=%s", id, submitted.SequenceID, submitted.Status)

	accepted, err := NewService(client).postReceiveAction(t.Context(), id, "accept")
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	t.Logf("accepted: ID=%s Status=%s", id, accepted.Status)

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	deadline := time.After(150 * time.Second)
	status := accepted.Status
	for status != shared.StatusComplete {
		switch status {
		case shared.StatusFailed, shared.StatusExpired, shared.StatusCancelled, shared.StatusDenied:
			t.Fatalf("receive %s reached %s before complete", id, status)
		}
		select {
		case <-t.Context().Done():
			t.Fatalf("stopped polling receive %s at status %s: %v", id, status, t.Context().Err())
		case <-deadline:
			t.Skipf("receive %s not complete after 150s: last status %s", id, status)
		case <-ticker.C:
		}
		polled, err := NewService(client).Get(t.Context(), id)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		status = polled.Status
		t.Logf("polled: ID=%s Status=%s", id, status)
	}

	refunded, err := NewService(client).Refund(t.Context(), id)
	if err != nil {
		t.Fatalf("Refund: %v", err)
	}
	t.Logf("refunded: ID=%s Status=%s", id, refunded.Status)
	switch refunded.Status {
	case shared.StatusPendingRefund, shared.StatusRefundProcessing, shared.StatusRefunded:
	default:
		t.Errorf("Refund: Status = %q, want pending_refund, refund_processing or refunded", refunded.Status)
	}
}
