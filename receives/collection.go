package receives

import "github.com/massigerardi/yellowcard-sdk/shared"

// Collection is a receive (collection) as returned by every receive endpoint:
// submit, get, get by sequence ID, accept, deny, cancel, refund and each item
// of the list. It is the single type for all of them and holds the union of
// their documented fields, which equals the 200 schema of
// reference/get-receive.md. A field that a response does not carry stays at
// its zero value (CD-31).
type Collection struct {
	ID                    string                   `json:"id"`
	ChannelID             string                   `json:"channelId"`
	ChannelType           shared.ChannelType       `json:"channelType"`
	PartnerID             string                   `json:"partnerId"`
	Currency              string                   `json:"currency"`        // local currency
	Country               string                   `json:"country"`         // ISO-3166 alpha-2
	Amount                shared.Amount            `json:"amount"`          // transaction value in USD
	ConvertedAmount       shared.Amount            `json:"convertedAmount"` // amount the payer pays in the local currency
	Rate                  shared.Amount            `json:"rate"`
	Recipient             shared.CustomerDetails   `json:"recipient"`
	Source                shared.FiatAccount       `json:"source"`
	SequenceID            string                   `json:"sequenceId"`
	Reason                string                   `json:"reason"`
	CreatedAt             shared.Timestamp         `json:"createdAt"`
	UpdatedAt             shared.Timestamp         `json:"updatedAt"`
	ExpiresAt             shared.Timestamp         `json:"expiresAt"`
	Status                shared.Status            `json:"status"` // CD-10
	BankInfo              CollectionBankInfo       `json:"bankInfo"`
	Reference             string                   `json:"reference"` // provider deposit reference shown to the payer
	RefundRetry           int                      `json:"refundRetry"`
	ServiceFeeAmountUSD   shared.Amount            `json:"serviceFeeAmountUSD"`
	ServiceFeeAmountLocal shared.Amount            `json:"serviceFeeAmountLocal"`
	NetworkFeeAmountUSD   shared.Amount            `json:"networkFeeAmountUSD"`
	NetworkFeeAmountLocal shared.Amount            `json:"networkFeeAmountLocal"`
	PartnerFeeAmountUSD   shared.Amount            `json:"partnerFeeAmountUSD"`
	PartnerFeeAmountLocal shared.Amount            `json:"partnerFeeAmountLocal"`
	RefundFeeAmountUSD    shared.Amount            `json:"refundFeeAmountUSD"` // fee charged when the collection is refunded
	RefundFeeAmountLocal  shared.Amount            `json:"refundFeeAmountLocal"`
	ForceAccept           bool                     `json:"forceAccept"`
	DirectSettlement      bool                     `json:"directSettlement"`
	FiatSettlement        bool                     `json:"fiatSettlement"`
	SettlementStatus      shared.Status            `json:"settlementStatus"` // sub-status of the settlement leg
	RedirectURL           string                   `json:"redirectUrl"`
	TravelRuleData        CollectionTravelRuleData `json:"travelRuleData"`
	MetaData              shared.FiatMetaData      `json:"metaData"`
	FiatWallet            string                   `json:"fiatWallet"`
	CustomerUID           string                   `json:"customerUID"`

	// ErrorCode is the failure reason, present when Status is failed or
	// denied. It is an open set; the documented values are listed on
	// reference/get-receive.md.
	ErrorCode string `json:"errorCode"`

	// SettlementInfo is not documented by any receive response schema. It
	// appears in the directSettlement description, and it reuses the request
	// type (D-18). It is nil unless the response includes it.
	SettlementInfo *SettlementInfo `json:"settlementInfo"`
}

// CollectionBankInfo is the account the payer pays into: the deposit
// instructions returned for a receive.
type CollectionBankInfo struct {
	Name             string `json:"name"`
	AccountNumber    string `json:"accountNumber"`
	AccountName      string `json:"accountName"`
	BranchCode       string `json:"branchCode"`
	PaymentLink      string `json:"paymentLink"`
	PixCopyPasteCode string `json:"pixCopyPasteCode"`
	QRCodeImageSrc   string `json:"qrCodeImageSrc"` // inline QR code the payer can scan
}

// CollectionTravelRuleData is the travel rule information attached to a
// receive.
type CollectionTravelRuleData struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Purpose   string `json:"purpose"`
}

// SettlementInfo is where a direct-settlement receive pays out in
// crypto (CD-32). CryptoCurrency and CryptoNetwork are required. WalletAddress
// is required unless InternalVault is true. There is no walletTag field. When
// InternalVault is true the server also needs DestinationVaultID; the SDK does
// not check this locally.
type SettlementInfo struct {
	WalletAddress      string         `json:"walletAddress,omitempty"`
	CryptoCurrency     string         `json:"cryptoCurrency"`
	CryptoNetwork      string         `json:"cryptoNetwork"`
	CryptoAmount       *shared.Amount `json:"cryptoAmount,omitempty"`
	CryptoLocalRate    *shared.Amount `json:"cryptoLocalRate,omitempty"`
	CryptoUSDRate      *shared.Amount `json:"cryptoUSDRate,omitempty"`
	InternalVault      bool           `json:"internalVault,omitempty"`
	DestinationVaultID string         `json:"destinationVaultId,omitempty"`
}
