package sends

import (
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/payouttest"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// TestSandboxAcceptDenySend accepts or denies sandbox sends. The sandbox
// rejects Accept and Deny on a send that is still created with
// PaymentInvalidState, so each subtest gets a send that has reached
// pending_approval through the shared payouttest.CreatePendingApproval helper
// (CD-44). Accept then passes on any status past approval (D-09), and Deny on
// denied. Both calls are bodyless POSTs (CD-2).
func TestSandboxAcceptDenySend(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	network := payouttest.SandboxNetwork(t, client)

	t.Run("Accept", func(t *testing.T) {
		created := payouttest.CreatePendingApproval(t, NewService(client).core, network)
		accepted, err := NewService(client).Accept(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("Accept: %v", err)
		}
		t.Logf("ID=%s SequenceID=%s Status=%s", accepted.ID, accepted.SequenceID, accepted.Status)
		if accepted.ID != created.ID {
			t.Errorf("ID = %q, want %q", accepted.ID, created.ID)
		}
		if !payouttest.PastApproval(accepted.Status) {
			t.Errorf("Status = %q, want a status past approval", accepted.Status)
		}
	})

	t.Run("Deny", func(t *testing.T) {
		created := payouttest.CreatePendingApproval(t, NewService(client).core, network)
		denied, err := NewService(client).Deny(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("Deny: %v", err)
		}
		t.Logf("ID=%s SequenceID=%s Status=%s", denied.ID, denied.SequenceID, denied.Status)
		if denied.ID != created.ID {
			t.Errorf("ID = %q, want %q", denied.ID, created.ID)
		}
		if denied.Status != shared.StatusDenied {
			t.Errorf("Status = %q, want %q", denied.Status, shared.StatusDenied)
		}
	})
}

// TestSandboxFailPendingLiquiditySend requires IsInvalidState when failing a
// fresh send created with Client.Do. ParkedPayout waits for pending_approval
// through payouttest.CreatePendingApproval before Accept (CD-44), then fails
// the accepted send once it parks, which the funded sandbox is not expected to
// do (D-10, CD-45). It changes state and logs only IDs, statuses, StatusCode
// and Code.
func TestSandboxFailPendingLiquiditySend(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	network := payouttest.SandboxNetwork(t, client)

	t.Run("InvalidState", func(t *testing.T) {
		var created shared.Payment
		if err := client.Do(t.Context(), http.MethodPost, pathSend, payouttest.SandboxBody(sandboxtest.UniqueSequenceID(t), network), &created); err != nil {
			t.Fatalf("create send: %v", err)
		}
		t.Logf("created: ID=%s SequenceID=%s Status=%s", created.ID, created.SequenceID, created.Status)

		_, err := NewService(client).FailPendingLiquidity(t.Context(), created.ID)
		var apiErr *shared.APIError
		if errors.As(err, &apiErr) {
			t.Logf("FailPendingLiquidity: StatusCode=%d Code=%s", apiErr.StatusCode, apiErr.Code)
		}
		if !shared.IsInvalidState(err) {
			t.Errorf("FailPendingLiquidity: IsInvalidState = false, err = %v", err)
		}
	})

	t.Run("ParkedPayout", func(t *testing.T) {
		created := payouttest.CreatePendingApproval(t, NewService(client).core, network)

		accepted, err := NewService(client).Accept(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("Accept: %v", err)
		}
		t.Logf("accepted: ID=%s Status=%s", created.ID, accepted.Status)

		payouttest.PollUntilParked(t, NewService(client).core.Get, created.ID)

		failed, err := NewService(client).FailPendingLiquidity(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("FailPendingLiquidity: %v", err)
		}
		t.Logf("failed: ID=%s Status=%s", created.ID, failed.Status)
		if failed.Status != shared.StatusFailed {
			t.Errorf("FailPendingLiquidity: Status = %q, want %q", failed.Status, shared.StatusFailed)
		}
	})
}
