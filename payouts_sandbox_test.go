package yellowcard

import (
	"testing"
	"time"
)

// createPendingApprovalPayout creates a sandbox payout through core and polls
// core.get once a second, for at most 30s, until the payout is
// pending_approval. Accept and Deny on a payout that is still created return
// PaymentInvalidState (CD-44), so tests call this before either. A 404 while
// polling is read-after-write lag and is retried (D-16). Any other error, a
// status other than created or pending_approval, or the 30s limit fails the
// test rather than skipping it, because the setup is broken. Payment tests pass
// client.Payments.core and send tests pass client.Sends.core. It logs only the
// ID, sequence ID and status.
func createPendingApprovalPayout(t *testing.T, core payoutCore, network Network) Payment {
	t.Helper()
	var created Payment
	if err := core.client.post(t.Context(), core.basePath, sandboxPayoutBody(uniqueSequenceID(t), network), &created); err != nil {
		t.Fatalf("create payout: %v", err)
	}
	t.Logf("created: ID=%s SequenceID=%s Status=%s", created.ID, created.SequenceID, created.Status)
	status := created.Status
	for attempt := 0; status != StatusPendingApproval && attempt < 30; attempt++ {
		time.Sleep(time.Second)
		payout, err := core.get(t.Context(), created.ID)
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
	if status != StatusPendingApproval {
		t.Fatalf("payout %s not pending_approval after 30s: last status %s", created.ID, status)
	}
	return created
}
