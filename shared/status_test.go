package shared

import "testing"

// allStatuses lists every Status constant in enums.go.
var allStatuses = []Status{
	StatusPreCreated, StatusCreated, StatusPendingApproval, StatusPendingKYC,
	StatusProcess, StatusProcessing, StatusPending, StatusPendingRefund,
	StatusPendingLiquidity, StatusPendingProvider,
	StatusPendingProviderLiquidity, StatusRefundProcessing, StatusComplete,
	StatusExpired, StatusFailed, StatusDenied, StatusRefunded, StatusCancelled,
	StatusRejected, StatusRefundFailed, StatusPendingSettlement,
	StatusPendingConfirmation, StatusPendingHashConfirmation,
	StatusHashConfirmationReceived, StatusSettlementPending,
	StatusSettlementProcessing, StatusSettlementComplete,
	StatusSettlementFailed, StatusPendingDocument, StatusDocumentCompleted,
}

func TestStatus_IsTerminal(t *testing.T) {
	tests := []struct {
		status Status
		want   bool
	}{
		{StatusPreCreated, false},
		{StatusCreated, false},
		{StatusPendingApproval, false},
		{StatusPendingKYC, false},
		{StatusProcess, false},
		{StatusProcessing, false},
		{StatusPending, false},
		{StatusPendingRefund, false},
		{StatusPendingLiquidity, false},
		{StatusPendingProvider, false},
		{StatusPendingProviderLiquidity, false},
		{StatusRefundProcessing, false},
		{StatusComplete, true},
		{StatusExpired, true},
		{StatusFailed, true},
		{StatusDenied, true},
		{StatusRefunded, true},
		{StatusCancelled, true},
		{StatusRejected, true},
		{StatusRefundFailed, true},
		{StatusPendingSettlement, false},
		{StatusPendingConfirmation, false},
		{StatusPendingHashConfirmation, false},
		{StatusHashConfirmationReceived, false},
		{StatusSettlementPending, false},
		{StatusSettlementProcessing, false},
		{StatusSettlementComplete, true},
		{StatusSettlementFailed, true},
		{StatusPendingDocument, false},
		{StatusDocumentCompleted, false},
		{"brand_new_status", false},
		{"", false},
		{"COMPLETE", false},
	}
	for _, tt := range tests {
		if got := tt.status.IsTerminal(); got != tt.want {
			t.Errorf("Status(%q).IsTerminal() = %v, want %v", tt.status, got, tt.want)
		}
	}
}

func TestStatus_IsPendingAction(t *testing.T) {
	tests := []struct {
		status Status
		want   bool
	}{
		{StatusPreCreated, false},
		{StatusCreated, false},
		{StatusPendingApproval, true},
		{StatusPendingKYC, false},
		{StatusProcess, false},
		{StatusProcessing, false},
		{StatusPending, false},
		{StatusPendingRefund, false},
		{StatusPendingLiquidity, false},
		{StatusPendingProvider, false},
		{StatusPendingProviderLiquidity, false},
		{StatusRefundProcessing, false},
		{StatusComplete, false},
		{StatusExpired, false},
		{StatusFailed, false},
		{StatusDenied, false},
		{StatusRefunded, false},
		{StatusCancelled, false},
		{StatusRejected, false},
		{StatusRefundFailed, false},
		{StatusPendingSettlement, false},
		{StatusPendingConfirmation, false},
		{StatusPendingHashConfirmation, false},
		{StatusHashConfirmationReceived, false},
		{StatusSettlementPending, false},
		{StatusSettlementProcessing, false},
		{StatusSettlementComplete, false},
		{StatusSettlementFailed, false},
		{StatusPendingDocument, false},
		{StatusDocumentCompleted, false},
		{"brand_new_status", false},
		{"", false},
		{"PENDING_APPROVAL", false},
	}
	for _, tt := range tests {
		if got := tt.status.IsPendingAction(); got != tt.want {
			t.Errorf("Status(%q).IsPendingAction() = %v, want %v", tt.status, got, tt.want)
		}
	}
}

func TestStatus_TerminalAndPendingActionDisjoint(t *testing.T) {
	for _, status := range allStatuses {
		if status.IsTerminal() && status.IsPendingAction() {
			t.Errorf("Status(%q) is both terminal and pending action", status)
		}
	}
}

func TestCustodyStatus_IsTerminal(t *testing.T) {
	tests := []struct {
		status CustodyStatus
		want   bool
	}{
		{CustodyStatusCreated, false},
		{CustodyStatusProcessing, false},
		{CustodyStatusComplete, true},
		{CustodyStatusFailed, true},
		{"brand_new_status", false},
		{"", false},
		{"COMPLETE", false},
	}
	for _, tt := range tests {
		if got := tt.status.IsTerminal(); got != tt.want {
			t.Errorf("CustodyStatus(%q).IsTerminal() = %v, want %v", tt.status, got, tt.want)
		}
	}
}
