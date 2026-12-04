package shared_test

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/massigerardi/yellowcard-sdk"
	"github.com/massigerardi/yellowcard-sdk/payments"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// findPayoutBySequenceID looks the payout up to 5 times, 2 seconds apart,
// because a lookup straight after a create can miss (read-after-write lag).
// It returns on the first answer other than not-found: the payout, or an error
// that leaves the outcome unknown. Only a miss on every attempt returns the
// not-found error.
func findPayoutBySequenceID(ctx context.Context, client *yellowcard.Client, sequenceID string) (*shared.Payment, error) {
	const attempts = 5
	var err error
	for attempt := range attempts {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(2 * time.Second):
			}
		}
		var payment *shared.Payment
		payment, err = client.Payments.GetBySequenceID(ctx, sequenceID)
		if !shared.IsNotFound(err) {
			return payment, err
		}
	}
	return nil, err
}

func ExampleShouldLookUpBeforeResubmit() {
	client, err := yellowcard.New("your-api-key", "your-secret-key", yellowcard.WithSandbox())
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// SequenceID is chosen by you and reused unchanged on any resubmit. Fill in
	// the rest of the payout as in the payments.Service.Submit documentation.
	params := payments.SubmitParams{SequenceID: "payout-2051"}

	payment, err := client.Payments.Submit(ctx, params)
	if shared.ShouldLookUpBeforeResubmit(err) {
		// The first request may have created the payout. Look it up on a fresh
		// context, because ctx may be the one that just expired.
		lookupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
		defer cancel()
		payment, err = findPayoutBySequenceID(lookupCtx, client, params.SequenceID)
		if shared.IsNotFound(err) {
			// Every lookup missed, so resubmit the same params with the same
			// sequenceId, never a new one. The API rejects a reused sequenceId
			// with a 400 PaymentValidationError and keeps the first payout
			// (CD-48), so this cannot pay twice. A 400 here can mean the first
			// submit did create it: look it up again before giving up.
			payment, err = client.Payments.Submit(lookupCtx, params)
		}
	}
	if err != nil {
		// Either the submit was rejected or never sent (fix it or give up), or
		// a lookup error other than not-found left the outcome still unknown:
		// try the lookup again later, never a new sequenceId.
		log.Fatal(err)
	}
	// A found payout is the one you created: adopt it. Check that its amount
	// and destination match params, then accept it if it is still
	// pending_approval and its ExpiresAt has not passed.
	fmt.Println(payment.ID, payment.Status)
}
