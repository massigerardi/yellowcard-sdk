package payouttest

import (
	"context"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/payout"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/referencedata"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// CreatePendingApproval creates a sandbox payout through core and polls
// core.Get once a second, for at most 30s, until the payout is
// pending_approval. Accept and Deny on a payout that is still created return
// PaymentInvalidState (CD-44), so tests call this before either. A 404 while
// polling is read-after-write lag and is retried (D-16). Any other error, a
// status other than created or pending_approval, or the 30s limit fails the
// test rather than skipping it, because the setup is broken. Payment tests pass
// the payments service core and send tests pass the sends service core. It
// logs only the ID, sequence ID and status.
func CreatePendingApproval(t *testing.T, core payout.Core, network referencedata.Network) shared.Payment {
	t.Helper()
	var created shared.Payment
	if err := core.Client.Post(t.Context(), core.BasePath, SandboxBody(sandboxtest.UniqueSequenceID(t), network), &created); err != nil {
		t.Fatalf("create payout: %v", err)
	}
	t.Logf("created: ID=%s SequenceID=%s Status=%s", created.ID, created.SequenceID, created.Status)
	status := created.Status
	for attempt := 0; status != shared.StatusPendingApproval && attempt < 30; attempt++ {
		time.Sleep(time.Second)
		payout, err := core.Get(t.Context(), created.ID)
		if shared.IsNotFound(err) {
			continue // a lookup can lag behind the create (D-16)
		}
		if err != nil {
			t.Fatalf("get payout %s: %v", created.ID, err)
		}
		status = payout.Status
		t.Logf("polled: ID=%s Status=%s", created.ID, status)
		if status != shared.StatusCreated && status != shared.StatusPendingApproval {
			t.Fatalf("payout %s reached %s before approval", created.ID, status)
		}
	}
	if status != shared.StatusPendingApproval {
		t.Fatalf("payout %s not pending_approval after 30s: last status %s", created.ID, status)
	}
	return created
}

// PollUntilParked calls get every 2s for at most 45s and returns the
// payout as soon as it is pending_liquidity or pending_provider. It skips the
// test when the payout reaches a final status or the deadline passes, so it
// never returns a payout that is not parked. It logs only the ID and status.
func PollUntilParked(t *testing.T, get func(ctx context.Context, id string) (*shared.Payment, error), id string) *shared.Payment {
	t.Helper()
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	deadline := time.After(45 * time.Second)
	var status shared.Status
	for {
		select {
		case <-t.Context().Done():
			t.Fatalf("stopped polling payout %s at status %s: %v", id, status, t.Context().Err())
		case <-deadline:
			t.Skipf("payout %s not parked after 45s: last status %s", id, status)
		case <-ticker.C:
		}
		payout, err := get(t.Context(), id)
		if err != nil {
			t.Fatalf("get payout %s: %v", id, err)
		}
		status = payout.Status
		t.Logf("polled: ID=%s Status=%s", id, status)
		switch status {
		case shared.StatusPendingLiquidity, shared.StatusPendingProvider:
			return payout
		case shared.StatusComplete, shared.StatusFailed, shared.StatusDenied, shared.StatusExpired:
			t.Skipf("payout %s reached %s without parking: the funded sandbox cannot exercise the fail success path (CD-45)", id, status)
		}
	}
}
