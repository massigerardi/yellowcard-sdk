package yellowcard

import (
	"errors"
	"net/http"
	"testing"
)

// TestSandboxAcceptDenySend accepts or denies sandbox sends. The sandbox
// rejects Accept and Deny on a send that is still created with
// PaymentInvalidState, so each subtest gets a send that has reached
// pending_approval through the shared createPendingApprovalPayout helper
// (CD-44). Accept then passes on any status past approval (D-09), and Deny on
// denied. Both calls are bodyless POSTs (CD-2).
func TestSandboxAcceptDenySend(t *testing.T) {
	client := sandboxClient(t)
	requireSandboxWrite(t)
	network := sandboxPayoutNetwork(t, client)

	t.Run("Accept", func(t *testing.T) {
		created := createPendingApprovalPayout(t, client.Sends.core, network)
		accepted, err := client.Sends.Accept(t.Context(), created.ID)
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
		created := createPendingApprovalPayout(t, client.Sends.core, network)
		denied, err := client.Sends.Deny(t.Context(), created.ID)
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

// TestSandboxFailPendingLiquiditySend requires IsInvalidState when failing a
// fresh send created with Client.Do. ParkedPayout waits for pending_approval
// through createPendingApprovalPayout before Accept (CD-44), then fails the
// accepted send once it parks, which the funded sandbox is not expected to do
// (D-10, CD-45). It changes state and logs only IDs, statuses, StatusCode and
// Code.
func TestSandboxFailPendingLiquiditySend(t *testing.T) {
	client := sandboxClient(t)
	requireSandboxWrite(t)
	network := sandboxPayoutNetwork(t, client)

	t.Run("InvalidState", func(t *testing.T) {
		var created Payment
		if err := client.Do(t.Context(), http.MethodPost, pathSend, sandboxPayoutBody(uniqueSequenceID(t), network), &created); err != nil {
			t.Fatalf("create send: %v", err)
		}
		t.Logf("created: ID=%s SequenceID=%s Status=%s", created.ID, created.SequenceID, created.Status)

		_, err := client.Sends.FailPendingLiquidity(t.Context(), created.ID)
		var apiErr *APIError
		if errors.As(err, &apiErr) {
			t.Logf("FailPendingLiquidity: StatusCode=%d Code=%s", apiErr.StatusCode, apiErr.Code)
		}
		if !IsInvalidState(err) {
			t.Errorf("FailPendingLiquidity: IsInvalidState = false, err = %v", err)
		}
	})

	t.Run("ParkedPayout", func(t *testing.T) {
		created := createPendingApprovalPayout(t, client.Sends.core, network)

		accepted, err := client.Sends.Accept(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("Accept: %v", err)
		}
		t.Logf("accepted: ID=%s Status=%s", created.ID, accepted.Status)

		pollPayoutUntilParked(t, client.Sends.core.get, created.ID)

		failed, err := client.Sends.FailPendingLiquidity(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("FailPendingLiquidity: %v", err)
		}
		t.Logf("failed: ID=%s Status=%s", created.ID, failed.Status)
		if failed.Status != StatusFailed {
			t.Errorf("FailPendingLiquidity: Status = %q, want %q", failed.Status, StatusFailed)
		}
	})
}
