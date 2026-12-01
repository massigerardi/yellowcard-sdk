package shared

// Payment is a payout as returned by every payout endpoint of both
// payments.Service and sends.Service: submit, get, get by sequence ID, accept,
// deny, fail pending liquidity and each item of the list. Their response
// schemas are identical, so Payment is the single type for all of them (D-02)
// and holds every documented field of the 200 schema of reference/get-send.md.
// A field that a response does not carry stays at its zero value. Payment
// never models the undocumented apiKey field some responses carry.
type Payment struct {
	ID              string          `json:"id"`
	ChannelID       string          `json:"channelId"`
	ChannelType     ChannelType     `json:"channelType"`
	PartnerID       string          `json:"partnerId"`
	Currency        string          `json:"currency"`        // local currency
	Country         string          `json:"country"`         // ISO-3166 alpha-2
	Amount          Amount          `json:"amount"`          // transaction value in USD
	ConvertedAmount Amount          `json:"convertedAmount"` // payout value in the local currency
	Rate            Amount          `json:"rate"`            // local-currency units per 1 USD
	Sender          CustomerDetails `json:"sender"`
	Destination     FiatAccount     `json:"destination"`
	SequenceID      string          `json:"sequenceId"`

	// Reason is the purpose of the payout. It is an open set; the documented
	// values are gift, bills, groceries, travel, health, entertainment,
	// housing, school-fees and other.
	Reason string `json:"reason"`

	SessionID             string                `json:"sessionId"`
	CreatedAt             Timestamp             `json:"createdAt"`
	UpdatedAt             Timestamp             `json:"updatedAt"`
	ExpiresAt             Timestamp             `json:"expiresAt"`
	Status                Status                `json:"status"` // CD-10
	ServiceFeeAmountUSD   Amount                `json:"serviceFeeAmountUSD"`
	ServiceFeeAmountLocal Amount                `json:"serviceFeeAmountLocal"`
	NetworkFeeAmountUSD   Amount                `json:"networkFeeAmountUSD"`
	NetworkFeeAmountLocal Amount                `json:"networkFeeAmountLocal"`
	PartnerFeeAmountUSD   Amount                `json:"partnerFeeAmountUSD"`
	PartnerFeeAmountLocal Amount                `json:"partnerFeeAmountLocal"`
	ForceAccept           bool                  `json:"forceAccept"`
	DirectSettlement      bool                  `json:"directSettlement"`
	FiatSettlement        bool                  `json:"fiatSettlement"`
	SettlementInfo        PaymentSettlementInfo `json:"settlementInfo"`
	FiatWallet            string                `json:"fiatWallet"`

	// ErrorCode is the failure reason, present when Status is failed or
	// denied. It is an open set; the documented values are listed on
	// reference/get-send.md.
	ErrorCode string `json:"errorCode"`

	MetaData             FiatMetaData `json:"metaData"`
	CustomerUID          string       `json:"customerUID"`
	PurposeOfRemittance  string       `json:"purposeOfRemittance"`
	IdentificationType   string       `json:"identificationType"`
	IdentificationNumber string       `json:"identificationNumber"`
	CUIT                 string       `json:"cuit"` // Argentine tax ID
	DocumentRequired     bool         `json:"documentRequired"`

	// DocumentSource is who supplies the payout's supporting document. It is
	// an open set; the documented values are GENERATED and PARTNER_UPLOADED.
	DocumentSource string `json:"documentSource"`

	GeneratedDocumentID string `json:"generatedDocumentId"`
	TotalCryptoReceived Amount `json:"totalCryptoReceived"`
	FiatReceived        Amount `json:"fiatReceived"`
}

// PaymentSettlementInfo is the crypto settlement leg of a payout. It is the
// response shape documented for payouts and is distinct from the receive
// receives.SettlementInfo (D-03).
type PaymentSettlementInfo struct {
	SenderAddress         string    `json:"senderAddress"`
	SenderAddresses       []string  `json:"senderAddresses"`
	RefundAddress         string    `json:"refundAddress"`
	WalletAddress         string    `json:"walletAddress"`
	CryptoCurrency        string    `json:"cryptoCurrency"`
	CryptoNetwork         string    `json:"cryptoNetwork"`
	CryptoAmount          Amount    `json:"cryptoAmount"`
	CryptoUSDRate         Amount    `json:"cryptoUSDRate"`
	OriginalQuoteUSD      Amount    `json:"originalQuoteUSD"`
	OriginalQuoteCrypto   Amount    `json:"originalQuoteCrypto"`
	ExpiresAt             Timestamp `json:"expiresAt"`
	TransactionHash       string    `json:"transactionHash"`
	TransactionHashes     []string  `json:"transactionHashes"`
	RefundTransactionHash string    `json:"refundTransactionHash"`
	RefundSettlementID    string    `json:"refundSettlementId"`
	RefundStatus          string    `json:"refundStatus"`
	LnInvoice             string    `json:"lnInvoice"` // Lightning invoice
	CryptoLocalRate       Amount    `json:"cryptoLocalRate"`
	SourceVaultID         string    `json:"sourceVaultId"`
	RefundToSourceAddress bool      `json:"refundToSourceAddress"`
	RefundWalletTag       string    `json:"refundWalletTag"`
}
