package transactions

import (
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// TestSandboxResubmitCustodySendSameSequenceID sends a custody INTERNAL send
// twice with the same sequenceId and requires the second to be rejected with
// HTTP 400 (IsValidation), as the sandbox did on 2026-12-03 (CD-37; CD-48 is
// the payout equivalent). It changes state and logs only IDs, statuses,
// status codes, error codes and booleans.
func TestSandboxResubmitCustodySendSameSequenceID(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	sourceVaultID, destinationVaultID := sandboxVaultPair(t, client)
	service := NewService(client)
	params := CustodySendCreateParams{
		Token:       "USDT_TRC20",
		Amount:      amount("1"),
		Destination: CustodyDestination{Type: shared.CustodyDestinationTypeInternal, VaultID: destinationVaultID},
		VaultID:     sourceVaultID,
		SequenceID:  sandboxtest.UniqueSequenceID(t),
		EndUserID:   sandboxtest.RandomReceiveUUID(t),
	}
	first, err := service.CreateSend(t.Context(), params)
	if err != nil {
		t.Fatalf("first send: %s", sandboxtest.ErrorSummary(err))
	}
	t.Logf("first send: ID=%s Status=%s", first.ID, first.Status)

	second, err := service.CreateSend(t.Context(), params)
	if err == nil {
		t.Fatalf("second send: ID=%s sameID=%t Status=%s, want a rejection", second.ID, second.ID == first.ID, second.Status)
	}
	t.Logf("second send: %s", sandboxtest.ErrorSummary(err))
	if !shared.IsValidation(err) {
		t.Errorf("second send: IsValidation = false, want true")
	}
}
