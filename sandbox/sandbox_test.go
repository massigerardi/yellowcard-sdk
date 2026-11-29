package sandbox

import "testing"

// TestDocumentedValues pins every constant to the literal on the Sandbox Testing
// docs page, so a changed character fails the test.
func TestDocumentedValues(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"SuccessBankAccount", SuccessBankAccount, "1111111111"},
		{"FailureBankAccount", FailureBankAccount, "0000000000"},
		{"SuccessAddressERC20", SuccessAddressERC20, "0xde0B295669a9FD93d5F28D9Ec85E40f4cb697BAe"},
		{"SuccessAddressTron", SuccessAddressTron, "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"},
		{"SuccessAddressBTC", SuccessAddressBTC, "bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq"},
		{"SuccessAddressSolana", SuccessAddressSolana, "So11111111111111111111111111111111111111112"},
		{"SuccessAddressLightning", SuccessAddressLightning, "SuccessfulbtcLightningNetworkssssss"},
		{"SuccessAddressPolygon", SuccessAddressPolygon, "0x1AF3F329e8BE154074D8769D1FFa4eE058B1DBc3"},
		{"FailureAddressERC20", FailureAddressERC20, "0x742d35Cc6634C0532925a3b844Bc454e4438f44e"},
		{"FailureAddressTron", FailureAddressTron, "TFvde3D6NQrjXrjqUsdwLTCvVhdPDYEBRV"},
		{"FailureAddressBTC", FailureAddressBTC, "bc1qf2kdgu2vlctqlnlxk4smkxd68grl5q2we8dzfd"},
		{"FailureAddressSolana", FailureAddressSolana, "Vote111111111111111111111111111111111111111"},
		{"FailureAddressLightning", FailureAddressLightning, "FailbtcLightningNetworkffffff"},
		{"FailureAddressPolygon", FailureAddressPolygon, "0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174"},
		{"CryptoReceiveSuccessMarker", CryptoReceiveSuccessMarker, "Successful"},
		{"CryptoReceiveFailureMarker", CryptoReceiveFailureMarker, "Failure"},
		{"RefundSuccessMarker", RefundSuccessMarker, "RefundSuccess"},
		{"RefundFailureMarker", RefundFailureMarker, "RefundFailure"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}
