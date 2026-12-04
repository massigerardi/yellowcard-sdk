package webhooks

import (
	"encoding/json"
	"fmt"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// CustodyTransaction decodes the custody transaction carried by a CUSTODY.*
// event. It works for any event whose Event has the exact CUSTODY. prefix
// (CD-11), so unknown custody states decode too. The custody payload is the
// transaction record at the top level of the body (CD-59).
//
// It reads Raw, so event must come from ParseWebhookEvent or WebhookHandler.
// The returned transaction's Status is a shared.CustodyStatus, unlike
// WebhookEvent.Status, which is a fiat shared.Status. Amounts follow the
// CustodyTransaction decoding rules (CD-54, CD-55). It sends no request.
//
// For any other event type it returns nil and an error without decoding Raw.
// When Raw does not decode, it returns nil and the wrapped decode error.
func (event *WebhookEvent) CustodyTransaction() (*shared.CustodyTransaction, error) {
	if !event.Event.IsCustody() {
		return nil, fmt.Errorf("yellowcard: webhook event %q is not a CUSTODY.* event", event.Event)
	}
	var transaction shared.CustodyTransaction
	if err := json.Unmarshal(event.Raw, &transaction); err != nil {
		return nil, fmt.Errorf("yellowcard: decode custody transaction: %w", err)
	}
	return &transaction, nil
}
