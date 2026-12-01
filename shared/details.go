package shared

import "encoding/json"

// CustomerDetails is the end customer's KYC details: the recipient of a
// receive (receives.Collection.Recipient) and the sender of a payout
// (Payment.Sender). For institutional customers BusinessName and BusinessID
// are set.
type CustomerDetails struct {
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

	// VerifiableCredentials is the optional verifiable-credentials payload
	// used for tbDEX flows, kept as the raw JSON the API returned. The payout
	// sender documents it; receive responses do not.
	VerifiableCredentials json.RawMessage `json:"verifiableCredentials"`
}

// FiatAccount is the bank or mobile-money account money moves from or to: the
// source of a receive (receives.Collection.Source) and the destination of a
// payout (Payment.Destination). It is the generic account schema shared across
// regions, so most fields stay empty for Africa transactions.
type FiatAccount struct {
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

// FiatMetaData holds the documented metadata flags of a receive or a payout.
// Keys the schemas do not document are dropped on decode.
type FiatMetaData struct {
	IsHighVolume    bool `json:"isHighVolume"`
	MultisigEnabled bool `json:"multisigEnabled"`
}
