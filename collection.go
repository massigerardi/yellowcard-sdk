package yellowcard

// Collection is a receive (collection) as returned by every receive endpoint:
// submit, get, get by sequence ID, accept, deny, cancel, refund and each item
// of the list. It is the single type for all of them and holds the union of
// their documented fields, which equals the 200 schema of
// reference/get-receive.md. A field that a response does not carry stays at
// its zero value (CD-31).
type Collection struct {
	ID                    string                   `json:"id"`
	ChannelID             string                   `json:"channelId"`
	ChannelType           ChannelType              `json:"channelType"`
	PartnerID             string                   `json:"partnerId"`
	Currency              string                   `json:"currency"`        // local currency
	Country               string                   `json:"country"`         // ISO-3166 alpha-2
	Amount                Amount                   `json:"amount"`          // transaction value in USD
	ConvertedAmount       Amount                   `json:"convertedAmount"` // amount the payer pays in the local currency
	Rate                  Amount                   `json:"rate"`
	Recipient             CollectionRecipient      `json:"recipient"`
	Source                CollectionSource         `json:"source"`
	SequenceID            string                   `json:"sequenceId"`
	Reason                string                   `json:"reason"`
	CreatedAt             Timestamp                `json:"createdAt"`
	UpdatedAt             Timestamp                `json:"updatedAt"`
	ExpiresAt             Timestamp                `json:"expiresAt"`
	Status                Status                   `json:"status"` // CD-10
	BankInfo              CollectionBankInfo       `json:"bankInfo"`
	Reference             string                   `json:"reference"` // provider deposit reference shown to the payer
	RefundRetry           int                      `json:"refundRetry"`
	ServiceFeeAmountUSD   Amount                   `json:"serviceFeeAmountUSD"`
	ServiceFeeAmountLocal Amount                   `json:"serviceFeeAmountLocal"`
	NetworkFeeAmountUSD   Amount                   `json:"networkFeeAmountUSD"`
	NetworkFeeAmountLocal Amount                   `json:"networkFeeAmountLocal"`
	PartnerFeeAmountUSD   Amount                   `json:"partnerFeeAmountUSD"`
	PartnerFeeAmountLocal Amount                   `json:"partnerFeeAmountLocal"`
	RefundFeeAmountUSD    Amount                   `json:"refundFeeAmountUSD"` // fee charged when the collection is refunded
	RefundFeeAmountLocal  Amount                   `json:"refundFeeAmountLocal"`
	ForceAccept           bool                     `json:"forceAccept"`
	DirectSettlement      bool                     `json:"directSettlement"`
	FiatSettlement        bool                     `json:"fiatSettlement"`
	SettlementStatus      Status                   `json:"settlementStatus"` // sub-status of the settlement leg
	RedirectURL           string                   `json:"redirectUrl"`
	TravelRuleData        CollectionTravelRuleData `json:"travelRuleData"`
	MetaData              CollectionMetaData       `json:"metaData"`
	FiatWallet            string                   `json:"fiatWallet"`
	CustomerUID           string                   `json:"customerUID"`

	// ErrorCode is the failure reason, present when Status is failed or
	// denied. It is an open set; the documented values are listed on
	// reference/get-receive.md.
	ErrorCode string `json:"errorCode"`

	// SettlementInfo is not documented by any receive response schema. It
	// appears in the directSettlement description, and it reuses the request
	// type (D-18). It is nil unless the response includes it.
	SettlementInfo *ReceiveSettlementInfo `json:"settlementInfo"`
}

// CollectionRecipient is the payer of a receive: the party that sent funds
// into the collection. For institutional customers BusinessName and
// BusinessID are set.
type CollectionRecipient struct {
	Name               string `json:"name"`
	Country            string `json:"country"`
	Phone              string `json:"phone"`
	Address            string `json:"address"`
	DOB                string `json:"dob"` // MM/DD/YYYY
	Email              string `json:"email"`
	IDNumber           string `json:"idNumber"`
	IDType             string `json:"idType"`
	AdditionalIDNumber string `json:"additionalIdNumber"`
	AdditionalIDType   string `json:"additionalIdType"`
	BusinessName       string `json:"businessName"`
	BusinessID         string `json:"businessId"`
	Alias              string `json:"alias"`
}

// CollectionSource is the account a receive is paid from. It is the generic
// source schema shared across regions, so most fields stay empty for Africa
// receives.
type CollectionSource struct {
	AccountNumber           string      `json:"accountNumber"`
	AccountType             AccountType `json:"accountType"`
	AccountBank             string      `json:"accountBank"`
	NetworkID               string      `json:"networkId"`
	NetworkName             string      `json:"networkName"`
	Country                 string      `json:"country"`
	AccountName             string      `json:"accountName"`
	PhoneNumber             string      `json:"phoneNumber"`
	Branch                  string      `json:"branch"`
	BranchCode              string      `json:"branchCode"`
	SwiftCode               string      `json:"swiftCode"`
	RoutingNumber           string      `json:"routingNumber"`
	FirstName               string      `json:"firstName"`
	LastName                string      `json:"lastName"`
	Email                   string      `json:"email"`
	Phone                   string      `json:"phone"`
	BusinessName            string      `json:"businessName"`
	BusinessID              string      `json:"businessId"`
	BusinessAddress         string      `json:"businessAddress"`
	DocumentReferenceNumber string      `json:"documentReferenceNumber"`
	TaxID                   string      `json:"taxId"`
	BankAccountType         string      `json:"bankAccountType"`
	OutboundTransactionType string      `json:"outboundTransactionType"`
	City                    string      `json:"city"`
	Address                 string      `json:"address"`
	State                   string      `json:"state"`
	PostalCode              string      `json:"postalCode"`
	Memo                    string      `json:"memo"`
	SortCode                string      `json:"sortCode"`
	BankName                string      `json:"bankName"`
	BankAddress             string      `json:"bankAddress"`
	BankCity                string      `json:"bankCity"`
	BankPostalCode          string      `json:"bankPostalCode"`
	BankCountry             string      `json:"bankCountry"`
	PixKeyType              string      `json:"pixKeyType"`
	IDType                  string      `json:"idType"`
	IDNumber                string      `json:"idNumber"`
	Occupation              string      `json:"occupation"`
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

// CollectionMetaData holds the documented receive metadata flags. Keys the
// schema does not document are dropped on decode.
type CollectionMetaData struct {
	IsHighVolume    bool `json:"isHighVolume"`
	MultisigEnabled bool `json:"multisigEnabled"`
}

// ReceiveSettlementInfo is where a direct-settlement receive pays out in
// crypto (CD-32). CryptoCurrency and CryptoNetwork are required. WalletAddress
// is required unless InternalVault is true. There is no walletTag field. When
// InternalVault is true the server also needs DestinationVaultID; the SDK does
// not check this locally.
type ReceiveSettlementInfo struct {
	WalletAddress      string  `json:"walletAddress,omitempty"`
	CryptoCurrency     string  `json:"cryptoCurrency"`
	CryptoNetwork      string  `json:"cryptoNetwork"`
	CryptoAmount       *Amount `json:"cryptoAmount,omitempty"`
	CryptoLocalRate    *Amount `json:"cryptoLocalRate,omitempty"`
	CryptoUSDRate      *Amount `json:"cryptoUSDRate,omitempty"`
	InternalVault      bool    `json:"internalVault,omitempty"`
	DestinationVaultID string  `json:"destinationVaultId,omitempty"`
}
