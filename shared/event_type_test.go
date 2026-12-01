package shared

import "testing"

func TestEventType_Constants(t *testing.T) {
	tests := []struct {
		got  EventType
		want string
	}{
		{EventTypeSendCreated, "SEND.CREATED"},
		{EventTypeSendPendingApproval, "SEND.PENDING_APPROVAL"},
		{EventTypeSendProcess, "SEND.PROCESS"},
		{EventTypeSendProcessing, "SEND.PROCESSING"},
		{EventTypeSendPendingLiquidity, "SEND.PENDING_LIQUIDITY"},
		{EventTypeSendPending, "SEND.PENDING"},
		{EventTypeSendPendingSettlement, "SEND.PENDING_SETTLEMENT"},
		{EventTypeSendPendingConfirmation, "SEND.PENDING_CONFIRMATION"},
		{EventTypeSendComplete, "SEND.COMPLETE"},
		{EventTypeSendFailed, "SEND.FAILED"},
		{EventTypeSendExpired, "SEND.EXPIRED"},
		{EventTypeReceiveCreated, "RECEIVE.CREATED"},
		{EventTypeReceivePendingApproval, "RECEIVE.PENDING_APPROVAL"},
		{EventTypeReceiveProcess, "RECEIVE.PROCESS"},
		{EventTypeReceiveProcessing, "RECEIVE.PROCESSING"},
		{EventTypeReceivePending, "RECEIVE.PENDING"},
		{EventTypeReceiveSettlementPending, "RECEIVE.SETTLEMENT_PENDING"},
		{EventTypeReceiveSettlementProcessing, "RECEIVE.SETTLEMENT_PROCESSING"},
		{EventTypeReceiveSettlementComplete, "RECEIVE.SETTLEMENT_COMPLETE"},
		{EventTypeReceiveComplete, "RECEIVE.COMPLETE"},
		{EventTypeReceiveFailed, "RECEIVE.FAILED"},
		{EventTypeReceivePendingRefund, "RECEIVE.PENDING_REFUND"},
		{EventTypeReceiveRefundProcessing, "RECEIVE.REFUND_PROCESSING"},
		{EventTypeReceiveRefundFailed, "RECEIVE.REFUND_FAILED"},
		{EventTypeReceiveRefunded, "RECEIVE.REFUNDED"},
		{EventTypeReceiveCancelled, "RECEIVE.CANCELLED"},
		{EventTypeReceiveExpired, "RECEIVE.EXPIRED"},
		{EventTypeCustodyCreated, "CUSTODY.CREATED"},
		{EventTypeCustodyProcessing, "CUSTODY.PROCESSING"},
		{EventTypeCustodyComplete, "CUSTODY.COMPLETE"},
		{EventTypeCustodyFailed, "CUSTODY.FAILED"},
		{EventTypePaymentCreated, "PAYMENT.CREATED"},
		{EventTypePaymentPendingApproval, "PAYMENT.PENDING_APPROVAL"},
		{EventTypePaymentProcess, "PAYMENT.PROCESS"},
		{EventTypePaymentProcessing, "PAYMENT.PROCESSING"},
		{EventTypePaymentPendingLiquidity, "PAYMENT.PENDING_LIQUIDITY"},
		{EventTypePaymentPending, "PAYMENT.PENDING"},
		{EventTypePaymentPendingSettlement, "PAYMENT.PENDING_SETTLEMENT"},
		{EventTypePaymentPendingConfirmation, "PAYMENT.PENDING_CONFIRMATION"},
		{EventTypePaymentComplete, "PAYMENT.COMPLETE"},
		{EventTypePaymentFailed, "PAYMENT.FAILED"},
		{EventTypePaymentExpired, "PAYMENT.EXPIRED"},
		{EventTypeCollectionCreated, "COLLECTION.CREATED"},
		{EventTypeCollectionPendingApproval, "COLLECTION.PENDING_APPROVAL"},
		{EventTypeCollectionProcess, "COLLECTION.PROCESS"},
		{EventTypeCollectionProcessing, "COLLECTION.PROCESSING"},
		{EventTypeCollectionPending, "COLLECTION.PENDING"},
		{EventTypeCollectionSettlementPending, "COLLECTION.SETTLEMENT_PENDING"},
		{EventTypeCollectionSettlementProcessing, "COLLECTION.SETTLEMENT_PROCESSING"},
		{EventTypeCollectionSettlementComplete, "COLLECTION.SETTLEMENT_COMPLETE"},
		{EventTypeCollectionComplete, "COLLECTION.COMPLETE"},
		{EventTypeCollectionFailed, "COLLECTION.FAILED"},
		{EventTypeCollectionPendingRefund, "COLLECTION.PENDING_REFUND"},
		{EventTypeCollectionRefundProcessing, "COLLECTION.REFUND_PROCESSING"},
		{EventTypeCollectionRefundFailed, "COLLECTION.REFUND_FAILED"},
		{EventTypeCollectionRefunded, "COLLECTION.REFUNDED"},
		{EventTypeCollectionCancelled, "COLLECTION.CANCELLED"},
		{EventTypeCollectionExpired, "COLLECTION.EXPIRED"},
	}
	for _, test := range tests {
		if string(test.got) != test.want {
			t.Errorf("constant = %q, want %q", test.got, test.want)
		}
	}
}

type eventTypeCase struct {
	event EventType
	want  bool
}

func runEventTypeCases(t *testing.T, method func(EventType) bool, tests []eventTypeCase) {
	t.Helper()
	for _, test := range tests {
		if got := method(test.event); got != test.want {
			t.Errorf("EventType(%q) = %v, want %v", test.event, got, test.want)
		}
	}
}

func TestEventType_IsSend(t *testing.T) {
	runEventTypeCases(t, EventType.IsSend, []eventTypeCase{
		{EventTypeSendComplete, true},
		{EventType("SEND.SOMETHING_NEW"), true},
		{EventTypePaymentComplete, false},
		{EventType("send.complete"), false},
		{EventType("SEND"), false},
		{EventType("CRYPTO_SEND.COMPLETE"), false},
		{EventTypeReceiveComplete, false},
		{EventType("VIBAN.PENDING"), false},
		{EventType(""), false},
	})
}

func TestEventType_IsReceive(t *testing.T) {
	runEventTypeCases(t, EventType.IsReceive, []eventTypeCase{
		{EventTypeReceiveFailed, true},
		{EventType("RECEIVE.SOMETHING_NEW"), true},
		{EventTypeCollectionFailed, false},
		{EventType("receive.failed"), false},
		{EventType("RECEIVE"), false},
		{EventType("CRYPTO_RECEIVE.COMPLETE"), false},
		{EventTypeSendComplete, false},
		{EventType("VIBAN.PENDING"), false},
		{EventType(""), false},
	})
}

func TestEventType_IsCustody(t *testing.T) {
	runEventTypeCases(t, EventType.IsCustody, []eventTypeCase{
		{EventTypeCustodyComplete, true},
		{EventType("CUSTODY.SOMETHING_NEW"), true},
		{EventType("custody.complete"), false},
		{EventType("CUSTODY"), false},
		{EventTypeSendComplete, false},
		{EventTypeReceiveComplete, false},
		{EventType("VIBAN.PENDING"), false},
		{EventType(""), false},
	})
}
