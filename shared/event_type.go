package shared

import "strings"

// EventType is the name of a webhook event, uppercase and dotted
// (RECEIVE.COMPLETE) as on webhooks-api.md and events-api.md (CD-11). It is an
// open set: unknown values decode unchanged and are never normalized.
type EventType string

// Send events: the SEND. prefix plus each state events-api.md lists for sends,
// including the Convert Currency send states (CD-52).
const (
	EventTypeSendCreated             EventType = "SEND.CREATED"
	EventTypeSendPendingApproval     EventType = "SEND.PENDING_APPROVAL"
	EventTypeSendProcess             EventType = "SEND.PROCESS"
	EventTypeSendProcessing          EventType = "SEND.PROCESSING"
	EventTypeSendPendingLiquidity    EventType = "SEND.PENDING_LIQUIDITY"
	EventTypeSendPending             EventType = "SEND.PENDING"
	EventTypeSendPendingSettlement   EventType = "SEND.PENDING_SETTLEMENT"
	EventTypeSendPendingConfirmation EventType = "SEND.PENDING_CONFIRMATION"
	EventTypeSendComplete            EventType = "SEND.COMPLETE"
	EventTypeSendFailed              EventType = "SEND.FAILED"
	EventTypeSendExpired             EventType = "SEND.EXPIRED"
)

// Receive events: the RECEIVE. prefix plus each state events-api.md lists for
// receives, including the Convert Currency receive and refund states (CD-52).
const (
	EventTypeReceiveCreated              EventType = "RECEIVE.CREATED"
	EventTypeReceivePendingApproval      EventType = "RECEIVE.PENDING_APPROVAL"
	EventTypeReceiveProcess              EventType = "RECEIVE.PROCESS"
	EventTypeReceiveProcessing           EventType = "RECEIVE.PROCESSING"
	EventTypeReceivePending              EventType = "RECEIVE.PENDING"
	EventTypeReceiveSettlementPending    EventType = "RECEIVE.SETTLEMENT_PENDING"
	EventTypeReceiveSettlementProcessing EventType = "RECEIVE.SETTLEMENT_PROCESSING"
	EventTypeReceiveSettlementComplete   EventType = "RECEIVE.SETTLEMENT_COMPLETE"
	EventTypeReceiveComplete             EventType = "RECEIVE.COMPLETE"
	EventTypeReceiveFailed               EventType = "RECEIVE.FAILED"
	EventTypeReceivePendingRefund        EventType = "RECEIVE.PENDING_REFUND"
	EventTypeReceiveRefundProcessing     EventType = "RECEIVE.REFUND_PROCESSING"
	EventTypeReceiveRefundFailed         EventType = "RECEIVE.REFUND_FAILED"
	EventTypeReceiveRefunded             EventType = "RECEIVE.REFUNDED"
	EventTypeReceiveCancelled            EventType = "RECEIVE.CANCELLED"
	EventTypeReceiveExpired              EventType = "RECEIVE.EXPIRED"
)

// Custody events, as listed on webhooks-api.md (CD-52).
const (
	EventTypeCustodyCreated    EventType = "CUSTODY.CREATED"
	EventTypeCustodyProcessing EventType = "CUSTODY.PROCESSING"
	EventTypeCustodyComplete   EventType = "CUSTODY.COMPLETE"
	EventTypeCustodyFailed     EventType = "CUSTODY.FAILED"
)

// Legacy send events: the PAYMENT. names webhooks-api.md marks as replaced by
// SEND. and to be removed in a future release. Each mirrors a send constant
// (CD-52).
const (
	// EventTypePaymentCreated is the legacy name of EventTypeSendCreated.
	//
	// Deprecated: Use EventTypeSendCreated.
	EventTypePaymentCreated EventType = "PAYMENT.CREATED"

	// EventTypePaymentPendingApproval is the legacy name of
	// EventTypeSendPendingApproval.
	//
	// Deprecated: Use EventTypeSendPendingApproval.
	EventTypePaymentPendingApproval EventType = "PAYMENT.PENDING_APPROVAL"

	// EventTypePaymentProcess is the legacy name of EventTypeSendProcess.
	//
	// Deprecated: Use EventTypeSendProcess.
	EventTypePaymentProcess EventType = "PAYMENT.PROCESS"

	// EventTypePaymentProcessing is the legacy name of EventTypeSendProcessing.
	//
	// Deprecated: Use EventTypeSendProcessing.
	EventTypePaymentProcessing EventType = "PAYMENT.PROCESSING"

	// EventTypePaymentPendingLiquidity is the legacy name of
	// EventTypeSendPendingLiquidity.
	//
	// Deprecated: Use EventTypeSendPendingLiquidity.
	EventTypePaymentPendingLiquidity EventType = "PAYMENT.PENDING_LIQUIDITY"

	// EventTypePaymentPending is the legacy name of EventTypeSendPending.
	//
	// Deprecated: Use EventTypeSendPending.
	EventTypePaymentPending EventType = "PAYMENT.PENDING"

	// EventTypePaymentPendingSettlement is the legacy name of
	// EventTypeSendPendingSettlement.
	//
	// Deprecated: Use EventTypeSendPendingSettlement.
	EventTypePaymentPendingSettlement EventType = "PAYMENT.PENDING_SETTLEMENT"

	// EventTypePaymentPendingConfirmation is the legacy name of
	// EventTypeSendPendingConfirmation.
	//
	// Deprecated: Use EventTypeSendPendingConfirmation.
	EventTypePaymentPendingConfirmation EventType = "PAYMENT.PENDING_CONFIRMATION"

	// EventTypePaymentComplete is the legacy name of EventTypeSendComplete.
	//
	// Deprecated: Use EventTypeSendComplete.
	EventTypePaymentComplete EventType = "PAYMENT.COMPLETE"

	// EventTypePaymentFailed is the legacy name of EventTypeSendFailed.
	//
	// Deprecated: Use EventTypeSendFailed.
	EventTypePaymentFailed EventType = "PAYMENT.FAILED"

	// EventTypePaymentExpired is the legacy name of EventTypeSendExpired.
	//
	// Deprecated: Use EventTypeSendExpired.
	EventTypePaymentExpired EventType = "PAYMENT.EXPIRED"
)

// Legacy receive events: the COLLECTION. names webhooks-api.md marks as
// replaced by RECEIVE. and to be removed in a future release. Each mirrors a
// receive constant (CD-52).
const (
	// EventTypeCollectionCreated is the legacy name of EventTypeReceiveCreated.
	//
	// Deprecated: Use EventTypeReceiveCreated.
	EventTypeCollectionCreated EventType = "COLLECTION.CREATED"

	// EventTypeCollectionPendingApproval is the legacy name of
	// EventTypeReceivePendingApproval.
	//
	// Deprecated: Use EventTypeReceivePendingApproval.
	EventTypeCollectionPendingApproval EventType = "COLLECTION.PENDING_APPROVAL"

	// EventTypeCollectionProcess is the legacy name of EventTypeReceiveProcess.
	//
	// Deprecated: Use EventTypeReceiveProcess.
	EventTypeCollectionProcess EventType = "COLLECTION.PROCESS"

	// EventTypeCollectionProcessing is the legacy name of
	// EventTypeReceiveProcessing.
	//
	// Deprecated: Use EventTypeReceiveProcessing.
	EventTypeCollectionProcessing EventType = "COLLECTION.PROCESSING"

	// EventTypeCollectionPending is the legacy name of EventTypeReceivePending.
	//
	// Deprecated: Use EventTypeReceivePending.
	EventTypeCollectionPending EventType = "COLLECTION.PENDING"

	// EventTypeCollectionSettlementPending is the legacy name of
	// EventTypeReceiveSettlementPending.
	//
	// Deprecated: Use EventTypeReceiveSettlementPending.
	EventTypeCollectionSettlementPending EventType = "COLLECTION.SETTLEMENT_PENDING"

	// EventTypeCollectionSettlementProcessing is the legacy name of
	// EventTypeReceiveSettlementProcessing.
	//
	// Deprecated: Use EventTypeReceiveSettlementProcessing.
	EventTypeCollectionSettlementProcessing EventType = "COLLECTION.SETTLEMENT_PROCESSING"

	// EventTypeCollectionSettlementComplete is the legacy name of
	// EventTypeReceiveSettlementComplete.
	//
	// Deprecated: Use EventTypeReceiveSettlementComplete.
	EventTypeCollectionSettlementComplete EventType = "COLLECTION.SETTLEMENT_COMPLETE"

	// EventTypeCollectionComplete is the legacy name of
	// EventTypeReceiveComplete.
	//
	// Deprecated: Use EventTypeReceiveComplete.
	EventTypeCollectionComplete EventType = "COLLECTION.COMPLETE"

	// EventTypeCollectionFailed is the legacy name of EventTypeReceiveFailed.
	//
	// Deprecated: Use EventTypeReceiveFailed.
	EventTypeCollectionFailed EventType = "COLLECTION.FAILED"

	// EventTypeCollectionPendingRefund is the legacy name of
	// EventTypeReceivePendingRefund.
	//
	// Deprecated: Use EventTypeReceivePendingRefund.
	EventTypeCollectionPendingRefund EventType = "COLLECTION.PENDING_REFUND"

	// EventTypeCollectionRefundProcessing is the legacy name of
	// EventTypeReceiveRefundProcessing.
	//
	// Deprecated: Use EventTypeReceiveRefundProcessing.
	EventTypeCollectionRefundProcessing EventType = "COLLECTION.REFUND_PROCESSING"

	// EventTypeCollectionRefundFailed is the legacy name of
	// EventTypeReceiveRefundFailed.
	//
	// Deprecated: Use EventTypeReceiveRefundFailed.
	EventTypeCollectionRefundFailed EventType = "COLLECTION.REFUND_FAILED"

	// EventTypeCollectionRefunded is the legacy name of
	// EventTypeReceiveRefunded.
	//
	// Deprecated: Use EventTypeReceiveRefunded.
	EventTypeCollectionRefunded EventType = "COLLECTION.REFUNDED"

	// EventTypeCollectionCancelled is the legacy name of
	// EventTypeReceiveCancelled.
	//
	// Deprecated: Use EventTypeReceiveCancelled.
	EventTypeCollectionCancelled EventType = "COLLECTION.CANCELLED"

	// EventTypeCollectionExpired is the legacy name of EventTypeReceiveExpired.
	//
	// Deprecated: Use EventTypeReceiveExpired.
	EventTypeCollectionExpired EventType = "COLLECTION.EXPIRED"
)

// IsSend reports whether e has the exact prefix "SEND.". The match is
// case-sensitive and never normalizes (CD-11), and unknown send states match.
// Legacy PAYMENT.* names do not match: accounts set to "both" get each event
// twice, once under each name, so match legacy deliveries with the deprecated
// EventTypePayment constants instead (CD-52).
func (e EventType) IsSend() bool {
	return strings.HasPrefix(string(e), "SEND.")
}

// IsReceive reports whether e has the exact prefix "RECEIVE.". The match is
// case-sensitive and never normalizes (CD-11), and unknown receive states
// match. Legacy COLLECTION.* names do not match: accounts set to "both" get
// each event twice, once under each name, so match legacy deliveries with the
// deprecated EventTypeCollection constants instead (CD-52).
func (e EventType) IsReceive() bool {
	return strings.HasPrefix(string(e), "RECEIVE.")
}

// IsCustody reports whether e has the exact prefix "CUSTODY.". The match is
// case-sensitive and never normalizes (CD-11), and unknown custody states
// match.
func (e EventType) IsCustody() bool {
	return strings.HasPrefix(string(e), "CUSTODY.")
}
