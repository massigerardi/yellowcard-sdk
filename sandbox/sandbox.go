// Package sandbox exports YellowCard's documented sandbox simulation values:
// bank and mobile money account numbers, crypto receiving addresses and name
// markers that make a sandbox transaction succeed or fail on purpose.
//
// The values take effect only against https://sandbox.api.yellowcard.io. Never
// use them in production, on mainnet or with real funds.
//
// Source: https://docs.yellowcard.engineering/docs/sandbox-testing-api
//
// Usage, for a mobile money destination in Nigeria that completes:
//
//	accountNumber := sandbox.SuccessMomoNumber("234") // "+2341111111111"
package sandbox

// SuccessBankAccount is the bank account number of a send destination or a
// receive source that makes the transaction reach status complete.
const SuccessBankAccount = "1111111111"

// FailureBankAccount is the bank account number of a send destination or a
// receive source that makes the transaction reach status failed.
const FailureBankAccount = "0000000000"

// SuccessMomoNumber returns the mobile money account number that makes a send
// or receive reach status complete. countryCode is the international calling
// code without the plus sign, for example "234" gives "+2341111111111".
func SuccessMomoNumber(countryCode string) string {
	return "+" + countryCode + "1111111111"
}

// FailureMomoNumber returns the mobile money account number that makes a send
// or receive reach status failed. countryCode is the international calling
// code without the plus sign, for example "234" gives "+2340000000000".
func FailureMomoNumber(countryCode string) string {
	return "+" + countryCode + "0000000000"
}

// Receiving addresses (settlementInfo.walletAddress) of a directSettlement
// transaction that simulate a successful crypto send.
const (
	// SuccessAddressERC20 is the ERC20 address that simulates a successful
	// crypto send.
	SuccessAddressERC20 = "0xde0B295669a9FD93d5F28D9Ec85E40f4cb697BAe"
	// SuccessAddressTron is the TRON address that simulates a successful
	// crypto send. The docs example pairs it with cryptoNetwork TRC20.
	SuccessAddressTron = "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
	// SuccessAddressBTC is the BTC address that simulates a successful crypto
	// send.
	SuccessAddressBTC = "bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq"
	// SuccessAddressSolana is the SOLANA address that simulates a successful
	// crypto send.
	SuccessAddressSolana = "So11111111111111111111111111111111111111112"
	// SuccessAddressLightning is the LIGHTNING address that simulates a
	// successful crypto send.
	SuccessAddressLightning = "SuccessfulbtcLightningNetworkssssss"
	// SuccessAddressPolygon is the POLYGON address that simulates a successful
	// crypto send.
	SuccessAddressPolygon = "0x1AF3F329e8BE154074D8769D1FFa4eE058B1DBc3"
)

// Receiving addresses (settlementInfo.walletAddress) of a directSettlement
// transaction that simulate a failed crypto send.
const (
	// FailureAddressERC20 is the ERC20 address that simulates a failed crypto
	// send.
	FailureAddressERC20 = "0x742d35Cc6634C0532925a3b844Bc454e4438f44e"
	// FailureAddressTron is the TRON address that simulates a failed crypto
	// send. The docs example pairs it with cryptoNetwork TRC20.
	FailureAddressTron = "TFvde3D6NQrjXrjqUsdwLTCvVhdPDYEBRV"
	// FailureAddressBTC is the BTC address that simulates a failed crypto
	// send.
	FailureAddressBTC = "bc1qf2kdgu2vlctqlnlxk4smkxd68grl5q2we8dzfd"
	// FailureAddressSolana is the SOLANA address that simulates a failed
	// crypto send.
	FailureAddressSolana = "Vote111111111111111111111111111111111111111"
	// FailureAddressLightning is the LIGHTNING address that simulates a failed
	// crypto send.
	FailureAddressLightning = "FailbtcLightningNetworkffffff"
	// FailureAddressPolygon is the POLYGON address that simulates a failed
	// crypto send.
	FailureAddressPolygon = "0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174"
)

// CryptoReceiveSuccessMarker is the marker that, placed anywhere in the
// sender's name on a directSettlement transaction, simulates the crypto
// receive leg succeeding.
const CryptoReceiveSuccessMarker = "Successful"

// CryptoReceiveFailureMarker is the marker that, placed anywhere in the
// sender's name on a directSettlement transaction, simulates the crypto
// receive leg failing.
const CryptoReceiveFailureMarker = "Failure"

// RefundSuccessMarker is the marker that, placed anywhere in the name or
// businessName of the relevant party (recipient on receives, sender on
// directSettlement sends), simulates a refund that ends in refunded. The
// marker is case-sensitive, and RefundFailureMarker takes precedence when both
// are present.
const RefundSuccessMarker = "RefundSuccess"

// RefundFailureMarker is the marker that, placed anywhere in the name or
// businessName of the relevant party (recipient on receives, sender on
// directSettlement sends), simulates a refund that ends in refund_failed. The
// marker is case-sensitive, and it takes precedence over RefundSuccessMarker
// when both are present.
const RefundFailureMarker = "RefundFailure"
