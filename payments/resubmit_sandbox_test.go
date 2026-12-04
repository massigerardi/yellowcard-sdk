package payments

import (
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// TestSandboxResubmitSameSequenceID records what the sandbox does with a
// second submit that reuses a sequenceId (D-19, CD-48), then requires the
// lookup loop of the README recipe to find the payout. It changes state, calls
// no Accept or Deny, and logs only IDs, statuses, status codes, error codes and
// booleans.
func TestSandboxResubmitSameSequenceID(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	service := NewService(client)
	params := sandboxSubmitParams(t, client)
	first, err := service.Submit(t.Context(), params)
	if err != nil {
		t.Fatalf("first submit: %s", sandboxtest.ErrorSummary(err))
	}

	second, err := service.Submit(t.Context(), params)
	if err != nil {
		t.Logf("second submit: %s", sandboxtest.ErrorSummary(err))
	} else {
		t.Logf("second submit: ID=%s sameID=%t Status=%s", second.ID, second.ID == first.ID, second.Status)
	}

	const attempts = 5
	var found *shared.Payment
	for attempt := range attempts {
		if attempt > 0 {
			time.Sleep(2 * time.Second)
		}
		found, err = service.GetBySequenceID(t.Context(), params.SequenceID)
		if !shared.IsNotFound(err) {
			break
		}
	}
	if err != nil {
		t.Fatalf("lookup: %s", sandboxtest.ErrorSummary(err))
	}
	t.Logf("lookup: ID=%s matchesFirst=%t", found.ID, found.ID == first.ID)
}
