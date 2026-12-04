package transactions

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// pathTransactions is the exact path of the custody transaction list, with no
// trailing slash (CD-17).
const pathTransactions = "/business/transactions"

// CustodyTransactionListParams filters Service.List. A zero-value field is
// not sent, and the server applies its own default for it.
type CustodyTransactionListParams struct {
	// VaultID filters by vault.
	VaultID string

	// StartDate and EndDate bound the date window. They are sent as ISO
	// dates (2006-01-02) in the time's own location, so the time of day and
	// the zone are dropped and the calendar date the caller built is sent
	// (CD-38).
	StartDate time.Time
	EndDate   time.Time

	// Token is CURRENCY_NETWORK, for example USDT_TRC20.
	Token string

	// Status filters by custody status.
	Status shared.CustodyStatus

	// SourceVaultID and DestinationVaultID filter by the source and the
	// destination vault.
	SourceVaultID      string
	DestinationVaultID string

	// SourceAddress and DestinationAddress filter by the source and the
	// destination blockchain address.
	SourceAddress      string
	DestinationAddress string

	// TransactionHash is the txHash filter, the blockchain transaction hash.
	TransactionHash string

	// PageSize is the page size, 1 to 100. The server defaults to 15. A
	// PageSize of 0 or below is not sent.
	PageSize int

	// Cursor is the Pagination.NextCursor of a previous page.
	Cursor string
}

// values returns the set filters as query parameters.
func (p CustodyTransactionListParams) values() url.Values {
	values := url.Values{}
	setIfNotEmpty(values, "vaultId", p.VaultID)
	if !p.StartDate.IsZero() {
		values.Set("startDate", p.StartDate.Format(time.DateOnly))
	}
	if !p.EndDate.IsZero() {
		values.Set("endDate", p.EndDate.Format(time.DateOnly))
	}
	setIfNotEmpty(values, "token", p.Token)
	setIfNotEmpty(values, "status", string(p.Status))
	setIfNotEmpty(values, "sourceVaultId", p.SourceVaultID)
	setIfNotEmpty(values, "destinationVaultId", p.DestinationVaultID)
	setIfNotEmpty(values, "sourceAddress", p.SourceAddress)
	setIfNotEmpty(values, "destinationAddress", p.DestinationAddress)
	setIfNotEmpty(values, "txHash", p.TransactionHash)
	if p.PageSize > 0 {
		values.Set("pageSize", strconv.Itoa(p.PageSize))
	}
	setIfNotEmpty(values, "cursor", p.Cursor)
	return values
}

// setIfNotEmpty sets key to value in values unless value is empty.
func setIfNotEmpty(values url.Values, key, value string) {
	if value != "" {
		values.Set(key, value)
	}
}

// CustodyTransactionPage is one page of GET /business/transactions: the
// custody transactions in the order of the response and the page metadata.
type CustodyTransactionPage struct {
	Transactions []shared.CustodyTransaction `json:"transactions"`
	Pagination   CustodyPagination           `json:"pagination"`
}

// CustodyPagination is the pagination object of a CustodyTransactionPage.
// PageSize is the page size the server applied, and Total is the server's
// count of matching transactions. NextCursor is the cursor of the next page;
// it is empty on the last page, where the server sends it null or not at all
// (CD-38).
type CustodyPagination struct {
	PageSize   int    `json:"pageSize"`
	NextCursor string `json:"nextCursor"`
	Total      int    `json:"total"`
}

// List lists custody transactions with GET /business/transactions
// (reference/list-transactions.md), with no trailing slash (CD-17), and
// returns one page. The SDK sends only the filters the caller sets and never
// fills in a default; StartDate and EndDate go out as ISO dates (CD-38).
// The page holds custody receives as well as sends; the sandbox sends a
// receive's networkFee as "", so its NetworkFee is nil (CD-54). An amount
// sent comma-grouped, such as "5,490.00", decodes without the commas (CD-55).
//
// The server pages by cursor, with a default page size of 15 and at most 100.
// To get the next page, pass Pagination.NextCursor back as Cursor with the
// same filters. An empty NextCursor (null, absent or empty in the response)
// means the last page (CD-38). To range over every page instead, use
// Service.All.
//
// An HTTP error returns *shared.APIError.
func (s *Service) List(ctx context.Context, params CustodyTransactionListParams) (*CustodyTransactionPage, error) {
	path := pathTransactions
	if query := params.values().Encode(); query != "" {
		path += "?" + query
	}
	var page CustodyTransactionPage
	if err := s.client.Get(ctx, path, &page); err != nil {
		return nil, err
	}
	return &page, nil
}
