package yellowcard

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"
	"time"
)

// pollPayoutUntilParked calls get every 2s for at most 45s and returns the
// payout as soon as it is pending_liquidity or pending_provider. It skips the
// test when the payout reaches a final status or the deadline passes, so it
// never returns a payout that is not parked. It logs only the ID and status.
func pollPayoutUntilParked(t *testing.T, get func(ctx context.Context, id string) (*Payment, error), id string) *Payment {
	t.Helper()
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	deadline := time.After(45 * time.Second)
	var status Status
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
		case StatusPendingLiquidity, StatusPendingProvider:
			return payout
		case StatusComplete, StatusFailed, StatusDenied, StatusExpired:
			t.Skipf("payout %s reached %s without parking: the funded sandbox cannot exercise the fail success path (CD-45)", id, status)
		}
	}
}

// TestSandboxFailPendingLiquidityPayment requires IsInvalidState when failing a
// fresh payout created with Client.Do. ParkedPayout waits for pending_approval
// through the shared createPendingApprovalPayout helper before Accept (CD-44),
// then fails the accepted payout once it parks, which the funded sandbox is not
// expected to do (D-10, CD-45). It changes state and logs only IDs, statuses,
// StatusCode and Code.
func TestSandboxFailPendingLiquidityPayment(t *testing.T) {
	client := sandboxClient(t)
	requireSandboxWrite(t)

	createPayout := func(t *testing.T) Payment {
		t.Helper()
		var created Payment
		body := sandboxPayoutBody(uniqueSequenceID(t), sandboxPayoutNetwork(t, client))
		if err := client.Do(t.Context(), http.MethodPost, pathPayments, body, &created); err != nil {
			t.Fatalf("create payout: %v", err)
		}
		t.Logf("created: ID=%s SequenceID=%s Status=%s", created.ID, created.SequenceID, created.Status)
		return created
	}

	t.Run("InvalidState", func(t *testing.T) {
		created := createPayout(t)

		_, err := client.Payments.FailPendingLiquidity(t.Context(), created.ID)
		var apiErr *APIError
		if errors.As(err, &apiErr) {
			t.Logf("FailPendingLiquidity: StatusCode=%d Code=%s", apiErr.StatusCode, apiErr.Code)
		}
		if !IsInvalidState(err) {
			t.Errorf("FailPendingLiquidity: IsInvalidState = false, err = %v", err)
		}
	})

	t.Run("ParkedPayout", func(t *testing.T) {
		created := createPendingApprovalPayout(t, client.Payments.core, sandboxPayoutNetwork(t, client))

		accepted, err := client.Payments.core.postAction(t.Context(), created.ID, "accept")
		if err != nil {
			t.Fatalf("accept: %v", err)
		}
		t.Logf("accepted: ID=%s Status=%s", created.ID, accepted.Status)

		getPayout := func(ctx context.Context, id string) (*Payment, error) {
			var payment Payment
			if err := client.Do(ctx, http.MethodGet, pathPayments+"/"+url.PathEscape(id), nil, &payment); err != nil {
				return nil, err
			}
			return &payment, nil
		}
		pollPayoutUntilParked(t, getPayout, created.ID)

		failed, err := client.Payments.FailPendingLiquidity(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("FailPendingLiquidity: %v", err)
		}
		t.Logf("failed: ID=%s Status=%s", created.ID, failed.Status)
		if failed.Status != StatusFailed {
			t.Errorf("FailPendingLiquidity: Status = %q, want %q", failed.Status, StatusFailed)
		}
	})
}
