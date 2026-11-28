package yellowcard

import (
	"encoding/json"
	"testing"
)

func TestEnum_UnknownValuesDecode(t *testing.T) {
	var got struct {
		Status       Status       `json:"status"`
		Event        EventType    `json:"event"`
		ChannelType  ChannelType  `json:"channelType"`
		CustomerType CustomerType `json:"customerType"`
		AccountType  AccountType  `json:"accountType"`
	}
	raw := []byte(`{"status":"brand_new_status","event":"SEND.SOMETHING_NEW","channelType":"crypto","customerType":"vip","accountType":"wallet"}`)
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got.Status != "brand_new_status" {
		t.Errorf("Status = %q, want %q", got.Status, "brand_new_status")
	}
	if got.Event != "SEND.SOMETHING_NEW" {
		t.Errorf("Event = %q, want %q", got.Event, "SEND.SOMETHING_NEW")
	}
	if got.ChannelType != "crypto" {
		t.Errorf("ChannelType = %q, want %q", got.ChannelType, "crypto")
	}
	if got.CustomerType != "vip" {
		t.Errorf("CustomerType = %q, want %q", got.CustomerType, "vip")
	}
	if got.AccountType != "wallet" {
		t.Errorf("AccountType = %q, want %q", got.AccountType, "wallet")
	}
}

func TestEnum_CaseIsSignificant(t *testing.T) {
	var got struct {
		Status Status `json:"status"`
	}
	if err := json.Unmarshal([]byte(`{"status":"COMPLETE"}`), &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got.Status != Status("COMPLETE") {
		t.Errorf("Status = %q, want %q", got.Status, "COMPLETE")
	}
	if got.Status == StatusComplete {
		t.Errorf("Status %q equals StatusComplete, want case preserved", got.Status)
	}
}

func TestEnum_EmptyValueDecodes(t *testing.T) {
	got := struct {
		Status Status `json:"status"`
	}{Status: "unset"}
	if err := json.Unmarshal([]byte(`{"status":""}`), &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got.Status != "" {
		t.Errorf("Status = %q, want empty", got.Status)
	}
}

func TestEnum_ConstantValues(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"StatusPreCreated", string(StatusPreCreated), "pre_created"},
		{"StatusCreated", string(StatusCreated), "created"},
		{"StatusPendingApproval", string(StatusPendingApproval), "pending_approval"},
		{"StatusPendingKYC", string(StatusPendingKYC), "pending_kyc"},
		{"StatusProcess", string(StatusProcess), "process"},
		{"StatusProcessing", string(StatusProcessing), "processing"},
		{"StatusPending", string(StatusPending), "pending"},
		{"StatusPendingRefund", string(StatusPendingRefund), "pending_refund"},
		{"StatusPendingLiquidity", string(StatusPendingLiquidity), "pending_liquidity"},
		{"StatusPendingProvider", string(StatusPendingProvider), "pending_provider"},
		{"StatusPendingProviderLiquidity", string(StatusPendingProviderLiquidity), "pending_provider_liquidity"},
		{"StatusRefundProcessing", string(StatusRefundProcessing), "refund_processing"},
		{"StatusComplete", string(StatusComplete), "complete"},
		{"StatusExpired", string(StatusExpired), "expired"},
		{"StatusFailed", string(StatusFailed), "failed"},
		{"StatusDenied", string(StatusDenied), "denied"},
		{"StatusRefunded", string(StatusRefunded), "refunded"},
		{"StatusCancelled", string(StatusCancelled), "cancelled"},
		{"StatusRejected", string(StatusRejected), "rejected"},
		{"StatusRefundFailed", string(StatusRefundFailed), "refund_failed"},
		{"StatusPendingSettlement", string(StatusPendingSettlement), "pending_settlement"},
		{"StatusPendingConfirmation", string(StatusPendingConfirmation), "pending_confirmation"},
		{"StatusPendingHashConfirmation", string(StatusPendingHashConfirmation), "pending_hash_confirmation"},
		{"StatusHashConfirmationReceived", string(StatusHashConfirmationReceived), "hash_confirmation_received"},
		{"StatusSettlementPending", string(StatusSettlementPending), "settlement_pending"},
		{"StatusSettlementProcessing", string(StatusSettlementProcessing), "settlement_processing"},
		{"StatusSettlementComplete", string(StatusSettlementComplete), "settlement_complete"},
		{"StatusSettlementFailed", string(StatusSettlementFailed), "settlement_failed"},
		{"StatusPendingDocument", string(StatusPendingDocument), "pending_document"},
		{"StatusDocumentCompleted", string(StatusDocumentCompleted), "document_completed"},
		{"ChannelTypeBank", string(ChannelTypeBank), "bank"},
		{"ChannelTypeMomo", string(ChannelTypeMomo), "momo"},
		{"ChannelTypeP2P", string(ChannelTypeP2P), "p2p"},
		{"ChannelTypeEFT", string(ChannelTypeEFT), "eft"},
		{"ChannelTypeCard", string(ChannelTypeCard), "card"},
		{"ChannelTypeYellowCardPin", string(ChannelTypeYellowCardPin), "yellowCardPin"},
		{"ChannelTypeP2PMomo", string(ChannelTypeP2PMomo), "p2pmomo"},
		{"ChannelTypeHighVolumeOTC", string(ChannelTypeHighVolumeOTC), "highvolumeotc"},
		{"ChannelTypeVirtualBank", string(ChannelTypeVirtualBank), "virtualbank"},
		{"CustomerTypeRetail", string(CustomerTypeRetail), "retail"},
		{"CustomerTypeInstitution", string(CustomerTypeInstitution), "institution"},
		{"AccountTypeBank", string(AccountTypeBank), "bank"},
		{"AccountTypeMomo", string(AccountTypeMomo), "momo"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}

type explicitFalseParams struct {
	DirectSettlement *bool `json:"directSettlement,omitempty"`
}

func TestExplicitFalse_SendsFalse(t *testing.T) {
	params := explicitFalseParams{DirectSettlement: new(false)}
	for i := range 2 {
		got, err := json.Marshal(params)
		if err != nil {
			t.Fatalf("Marshal call %d: %v", i+1, err)
		}
		if string(got) != `{"directSettlement":false}` {
			t.Errorf("Marshal call %d = %s, want %s", i+1, got, `{"directSettlement":false}`)
		}
	}
}

func TestExplicitFalse_SendsTrue(t *testing.T) {
	got, err := json.Marshal(explicitFalseParams{DirectSettlement: new(true)})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(got) != `{"directSettlement":true}` {
		t.Errorf("Marshal = %s, want %s", got, `{"directSettlement":true}`)
	}
}

func TestExplicitFalse_NilOmits(t *testing.T) {
	got, err := json.Marshal(explicitFalseParams{})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(got) != `{}` {
		t.Errorf("Marshal = %s, want %s", got, `{}`)
	}
}
