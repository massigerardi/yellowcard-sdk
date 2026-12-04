package shared

import (
	"bytes"
	"encoding/json"
	"regexp"
)

// CustodyStatus is the lifecycle state of a custody (crypto) send or receive.
// It is an open set: unknown values decode unchanged and are never
// normalized. Values come from the status enum on reference/create-send.md
// and reference/get-custody-send.md. A CustodyStatus is never compared with a
// fiat Status.
type CustodyStatus string

// The CustodyStatus values the spec documents.
const (
	CustodyStatusCreated    CustodyStatus = "created"
	CustodyStatusProcessing CustodyStatus = "processing"
	CustodyStatusComplete   CustodyStatus = "complete"
	CustodyStatusFailed     CustodyStatus = "failed"
)

// IsTerminal reports whether s is terminal: YellowCard moves the custody
// transaction no further unless the caller makes a new request. It is true
// for complete and failed. Unknown values, including differently cased
// spellings, return false (CD-56).
func (s CustodyStatus) IsTerminal() bool {
	switch s {
	case CustodyStatusComplete, CustodyStatusFailed:
		return true
	}
	return false
}

// CustodyDestinationType is where a custody send goes: INTERNAL is
// vault-to-vault, EXTERNAL is an off-platform blockchain address and
// USD_BALANCE settles into the partner USD balance. It is an open set:
// unknown values decode unchanged and are never normalized. Values come from
// the destination type enum on reference/create-send.md and
// reference/get-custody-send.md.
type CustodyDestinationType string

// The CustodyDestinationType values the spec documents.
const (
	CustodyDestinationTypeInternal   CustodyDestinationType = "INTERNAL"
	CustodyDestinationTypeExternal   CustodyDestinationType = "EXTERNAL"
	CustodyDestinationTypeUSDBalance CustodyDestinationType = "USD_BALANCE"
)

// CustodyTransaction is a custody (crypto) send or receive transaction, as
// returned by POST /business/sends (reference/create-send.md),
// GET /business/sends/{id} (reference/get-custody-send.md) and
// GET /business/transactions (reference/list-transactions.md).
//
// Token is CURRENCY_NETWORK (for example USDT_TRC20), and Type is send or
// receive. CreatedAt and UpdatedAt are ISO date-time strings (CD-8).
// DestinationTag is the memo or tag of memo networks (XRP, XLM, TON).
// ExternalID is the custody provider's transaction reference. TravelRuleData
// holds the counterparty KYC fields of an EXTERNAL send, keyed as the
// travel-rule config defines them. NetworkFee is nil when the server sends
// networkFee as "", null or not at all, as the sandbox does on custody
// receives (CD-54). An amount sent as a comma-grouped string, such as
// "5,490.00", decodes without the commas (CD-55).
type CustodyTransaction struct {
	ID                 string                 `json:"id"`
	SequenceID         string                 `json:"sequenceId"`
	PartnerID          string                 `json:"partnerId"`
	EndUserID          string                 `json:"endUserId"`
	Amount             Amount                 `json:"amount"`     // in token units, not USD
	NetworkFee         *Amount                `json:"networkFee"` // on-chain gas cost, in the network's native asset
	Token              string                 `json:"token"`
	Currency           string                 `json:"currency"`
	Network            string                 `json:"network"`
	Type               string                 `json:"type"`
	DestinationType    CustodyDestinationType `json:"destinationType"`
	Status             CustodyStatus          `json:"status"`
	CreatedAt          Timestamp              `json:"createdAt"`
	UpdatedAt          Timestamp              `json:"updatedAt"`
	ExternalID         string                 `json:"externalId"`
	TransactionHash    string                 `json:"transactionHash"`
	DestinationAddress string                 `json:"destinationAddress"`
	DestinationTag     string                 `json:"destinationTag"`
	DestinationVaultID string                 `json:"destinationVaultId"`
	SourceAddress      string                 `json:"sourceAddress"`
	SourceVaultID      string                 `json:"sourceVaultId"`
	Error              string                 `json:"error"`
	CountryCode        string                 `json:"countryCode"`
	TravelRuleData     map[string]any         `json:"travelRuleData"`
}

// groupedAmount matches a JSON string holding a comma-grouped decimal, such
// as "5,490.00" or "-1,234,567.891" (CD-55).
var groupedAmount = regexp.MustCompile(`^"-?[0-9]{1,3}(,[0-9]{3})+(\.[0-9]+)?"$`)

// UnmarshalJSON decodes a custody transaction. A comma-grouped amount string
// decodes without the commas (CD-55); any other amount must be a valid Amount
// (CD-9). A networkFee of "", null or absent leaves NetworkFee nil (CD-54);
// any other value must be a valid Amount (CD-9).
func (t *CustodyTransaction) UnmarshalJSON(data []byte) error {
	type plainTransaction CustodyTransaction
	var wire struct {
		plainTransaction
		Amount     json.RawMessage `json:"amount"`
		NetworkFee json.RawMessage `json:"networkFee"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*t = CustodyTransaction(wire.plainTransaction)
	amount := wire.Amount
	if groupedAmount.Match(amount) {
		amount = bytes.ReplaceAll(amount, []byte(","), nil)
	}
	if len(amount) > 0 {
		if err := json.Unmarshal(amount, &t.Amount); err != nil {
			return err
		}
	}
	switch string(wire.NetworkFee) {
	case "", "null", `""`:
		return nil
	}
	var networkFee Amount
	if err := json.Unmarshal(wire.NetworkFee, &networkFee); err != nil {
		return err
	}
	t.NetworkFee = &networkFee
	return nil
}
