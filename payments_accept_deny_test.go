package yellowcard

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestPaymentsService_Accept(t *testing.T) {
	const wantURI = "/business/payments/ba7d68a4-9fab-51f7-b56c-985d335bd709/accept"
	client, server := newFakeServer(t, map[string]fakeRoute{
		"POST " + wantURI: {status: http.StatusOK, fixture: "spec/accept-send.json"},
	})

	payment, err := client.Payments.Accept(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if err != nil {
		t.Fatal(err)
	}

	if payment.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", payment.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if payment.Status != StatusComplete {
		t.Errorf("Status = %q, want %q", payment.Status, StatusComplete)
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
}

func TestPaymentsService_Deny(t *testing.T) {
	const wantURI = "/business/payments/ba7d68a4-9fab-51f7-b56c-985d335bd709/deny"
	client, server := newFakeServer(t, map[string]fakeRoute{
		"POST " + wantURI: {status: http.StatusOK, fixture: "spec/deny-send.json"},
	})

	payment, err := client.Payments.Deny(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if err != nil {
		t.Fatal(err)
	}

	if payment.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", payment.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if payment.Status != StatusComplete {
		t.Errorf("Status = %q, want %q", payment.Status, StatusComplete)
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
}

func TestPaymentsService_AcceptDenyRejectUnsafeID(t *testing.T) {
	methods := []struct {
		name string
		call func(*PaymentsService, string) (*Payment, error)
	}{
		{"Accept", func(s *PaymentsService, id string) (*Payment, error) {
			return s.Accept(context.Background(), id)
		}},
		{"Deny", func(s *PaymentsService, id string) (*Payment, error) {
			return s.Deny(context.Background(), id)
		}},
	}
	for _, method := range methods {
		for _, id := range []string{"", ".", ".."} {
			t.Run(method.name+"/"+id, func(t *testing.T) {
				client, server := newFakeServer(t, map[string]fakeRoute{})

				payment, err := method.call(client.Payments, id)
				if payment != nil {
					t.Errorf("payment is not nil, want nil")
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

// payoutPastApproval reports whether a payout status is past approval (D-09).
// Statuses are an open set (CD-10), so it lists the not-yet-approved and
// terminal-failure states instead of the successful ones.
func payoutPastApproval(status Status) bool {
	switch status {
	case StatusCreated, StatusPendingApproval, StatusDenied, StatusFailed, StatusExpired, "":
		return false
	}
	return true
}

func TestPayoutPastApproval(t *testing.T) {
	cases := []struct {
		status Status
		want   bool
	}{
		{StatusProcess, true},
		{StatusProcessing, true},
		{StatusPending, true},
		{StatusPendingLiquidity, true},
		{StatusPendingProvider, true},
		{StatusComplete, true},
		{StatusPendingSettlement, true},
		{StatusCreated, false},
		{StatusPendingApproval, false},
		{StatusDenied, false},
		{StatusFailed, false},
		{StatusExpired, false},
		{"", false},
	}
	for _, testCase := range cases {
		if got := payoutPastApproval(testCase.status); got != testCase.want {
			t.Errorf("payoutPastApproval(%q) = %t, want %t", testCase.status, got, testCase.want)
		}
	}
}

// TestSandboxAcceptDenyPayment creates payouts with Client.Do and accepts or
// denies them. The sandbox rejects Accept and Deny on a payout that is still
// created with PaymentInvalidState, so each subtest waits until Get reports
// pending_approval. Accept then passes on any status past approval (D-09), and
// Deny on denied. Both calls are bodyless POSTs (CD-2).
func TestSandboxAcceptDenyPayment(t *testing.T) {
	client := sandboxClient(t)
	requireSandboxWrite(t)
	network := sandboxPayoutNetwork(t, client)

	createPendingPayout := func(t *testing.T) Payment {
		t.Helper()
		var created Payment
		if err := client.Do(t.Context(), http.MethodPost, pathPayments, sandboxPayoutBody(uniqueSequenceID(t), network), &created); err != nil {
			t.Fatalf("create payout: %v", err)
		}
		status := created.Status
		for attempt := 1; status != StatusPendingApproval; attempt++ {
			if attempt > 30 {
				t.Fatalf("payout %s not pending_approval after 30s: last status %s", created.ID, status)
			}
			time.Sleep(time.Second)
			payout, err := client.Payments.Get(t.Context(), created.ID)
			if IsNotFound(err) {
				continue // a lookup can lag behind the create (D-16)
			}
			if err != nil {
				t.Fatalf("get payout %s: %v", created.ID, err)
			}
			status = payout.Status
			t.Logf("polled: ID=%s Status=%s", created.ID, status)
			if status != StatusCreated && status != StatusPendingApproval {
				t.Fatalf("payout %s reached %s before approval", created.ID, status)
			}
		}
		return created
	}

	t.Run("Accept", func(t *testing.T) {
		created := createPendingPayout(t)
		accepted, err := client.Payments.Accept(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("Accept: %v", err)
		}
		t.Logf("ID=%s SequenceID=%s Status=%s", accepted.ID, accepted.SequenceID, accepted.Status)
		if accepted.ID != created.ID {
			t.Errorf("ID = %q, want %q", accepted.ID, created.ID)
		}
		if !payoutPastApproval(accepted.Status) {
			t.Errorf("Status = %q, want a status past approval", accepted.Status)
		}
	})

	t.Run("Deny", func(t *testing.T) {
		created := createPendingPayout(t)
		denied, err := client.Payments.Deny(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("Deny: %v", err)
		}
		t.Logf("ID=%s SequenceID=%s Status=%s", denied.ID, denied.SequenceID, denied.Status)
		if denied.ID != created.ID {
			t.Errorf("ID = %q, want %q", denied.ID, created.ID)
		}
		if denied.Status != StatusDenied {
			t.Errorf("Status = %q, want %q", denied.Status, StatusDenied)
		}
	})
}
