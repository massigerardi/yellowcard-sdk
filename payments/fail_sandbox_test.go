package payments

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/payouttest"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// TestSandboxFailPendingLiquidityPayment requires IsInvalidState when failing a
// fresh payout created with Client.Do. ParkedPayout waits for pending_approval
// through the shared payouttest.CreatePendingApproval helper before Accept
// (CD-44), then fails the accepted payout once it parks, which the funded
// sandbox is not expected to do (D-10, CD-45). It changes state and logs only
// IDs, statuses, StatusCode and Code.
func TestSandboxFailPendingLiquidityPayment(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	createPayout := func(t *testing.T) shared.Payment {
		t.Helper()
		var created shared.Payment
		body := payouttest.SandboxBody(sandboxtest.UniqueSequenceID(t), payouttest.SandboxNetwork(t, client))
		if err := client.Do(t.Context(), http.MethodPost, pathPayments, body, &created); err != nil {
			t.Fatalf("create payout: %v", err)
		}
		t.Logf("created: ID=%s SequenceID=%s Status=%s", created.ID, created.SequenceID, created.Status)
		return created
	}

	t.Run("InvalidState", func(t *testing.T) {
		created := createPayout(t)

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
		created := payouttest.CreatePendingApproval(t, NewService(client).core, payouttest.SandboxNetwork(t, client))

		accepted, err := NewService(client).core.PostAction(t.Context(), created.ID, "accept")
		if err != nil {
			t.Fatalf("accept: %v", err)
		}
		t.Logf("accepted: ID=%s Status=%s", created.ID, accepted.Status)

		getPayout := func(ctx context.Context, id string) (*shared.Payment, error) {
			var payment shared.Payment
			if err := client.Do(ctx, http.MethodGet, pathPayments+"/"+url.PathEscape(id), nil, &payment); err != nil {
				return nil, err
			}
			return &payment, nil
		}
		payouttest.PollUntilParked(t, getPayout, created.ID)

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
