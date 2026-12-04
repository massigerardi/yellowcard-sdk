package transactions

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

var listTransactionsRoute = map[string]fakeserver.Route{
	"GET /business/transactions": {Status: http.StatusOK, Fixture: "spec/list-transactions.json"},
}

// TestTransactionsService_List serves spec/list-transactions.json, assembled
// from the per-property examples of reference/list-transactions.md, which has
// no whole-response example. Empty params send no query at all.
func TestTransactionsService_List(t *testing.T) {
	client, server := fakeserver.New(t, listTransactionsRoute)

	page, err := NewService(client).List(context.Background(), CustodyTransactionListParams{})
	if err != nil {
		t.Fatal(err)
	}
	assertSendGet(t, server, "/business/transactions")

	if len(page.Transactions) != 1 {
		t.Fatalf("got %d transactions, want 1", len(page.Transactions))
	}
	assertSpecTransaction(t, &page.Transactions[0])
	if page.Pagination.PageSize != 15 {
		t.Errorf("Pagination.PageSize = %d, want 15", page.Pagination.PageSize)
	}
	if page.Pagination.NextCursor != "eyJpZCI6IjEyMzkyMjdkIn0=" {
		t.Errorf("Pagination.NextCursor = %q, want %q", page.Pagination.NextCursor, "eyJpZCI6IjEyMzkyMjdkIn0=")
	}
	if page.Pagination.Total != 137 {
		t.Errorf("Pagination.Total = %d, want 137", page.Pagination.Total)
	}
}

// TestTransactionsService_ListEncodesEveryFilter sets every filter to a
// distinct value. StartDate is just after midnight in WAT, so its UTC date is
// 2026-03-31; the date sent is the caller's 2026-04-01 (CD-38).
func TestTransactionsService_ListEncodesEveryFilter(t *testing.T) {
	const wantURI = "/business/transactions?cursor=eyJpZCI6IjEyMzkyMjdkIn0%3D" +
		"&destinationAddress=0x742d35Cc6634C0532925a3b844Bc454e4438f44e" +
		"&destinationVaultId=0d4f2a1c-9b3e-4c8d-a1e6-7b3e5c9a2f14" +
		"&endDate=2026-04-30&pageSize=25" +
		"&sourceAddress=TXFBqBbqJommqZf7BV8mxC6Dp5eGqx7c9E" +
		"&sourceVaultId=7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45" +
		"&startDate=2026-04-01&status=complete&token=USDT_TRC20" +
		"&txHash=3c9e5a2f8b7d6a5f0c3e2d1b8a9f7e6d5c4b3a2f1e0d9c8b7a6f5e4d3c2b1a09" +
		"&vaultId=5e6f7a8b-1c2d-4e3f-9a0b-c1d2e3f4a5b6"
	client, server := fakeserver.New(t, listTransactionsRoute)

	_, err := NewService(client).List(context.Background(), CustodyTransactionListParams{
		VaultID:            "5e6f7a8b-1c2d-4e3f-9a0b-c1d2e3f4a5b6",
		StartDate:          time.Date(2026, 4, 1, 0, 30, 0, 0, time.FixedZone("WAT", 3600)),
		EndDate:            time.Date(2026, 4, 30, 18, 45, 10, 0, time.UTC),
		Token:              "USDT_TRC20",
		Status:             shared.CustodyStatusComplete,
		SourceVaultID:      "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45",
		DestinationVaultID: "0d4f2a1c-9b3e-4c8d-a1e6-7b3e5c9a2f14",
		SourceAddress:      "TXFBqBbqJommqZf7BV8mxC6Dp5eGqx7c9E",
		DestinationAddress: "0x742d35Cc6634C0532925a3b844Bc454e4438f44e",
		TransactionHash:    "3c9e5a2f8b7d6a5f0c3e2d1b8a9f7e6d5c4b3a2f1e0d9c8b7a6f5e4d3c2b1a09",
		PageSize:           25,
		Cursor:             "eyJpZCI6IjEyMzkyMjdkIn0=",
	})
	if err != nil {
		t.Fatal(err)
	}
	assertSendGet(t, server, wantURI)
}

func TestTransactionsService_ListOmitsNonPositivePageSize(t *testing.T) {
	for _, pageSize := range []int{0, -1} {
		client, server := fakeserver.New(t, listTransactionsRoute)
		if _, err := NewService(client).List(context.Background(), CustodyTransactionListParams{PageSize: pageSize}); err != nil {
			t.Fatal(err)
		}
		assertSendGet(t, server, "/business/transactions")
	}
}

// TestTransactionsService_List_JSONTagsMatchSpec compares the fixture's keys
// with the CustodyTransactionPage and CustodyPagination json tags exactly,
// since encoding/json matches keys case-insensitively. The transaction item
// is covered by TestTransactionsService_GetSend_JSONTagsMatchSpec.
func TestTransactionsService_List_JSONTagsMatchSpec(t *testing.T) {
	data, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "list-transactions.json"))
	if err != nil {
		t.Fatal(err)
	}
	var page map[string]any
	if err := json.Unmarshal(data, &page); err != nil {
		t.Fatal(err)
	}
	testkit.CheckDocumentedKeys(t, reflect.TypeFor[CustodyTransactionPage](), page, "", nil)
}

// TestTransactionsService_List_LastPage decodes inline response literals: a
// null or absent nextCursor marks the last page and decodes to "" (CD-38).
func TestTransactionsService_List_LastPage(t *testing.T) {
	for _, body := range []string{
		`{"transactions":[],"pagination":{"pageSize":15,"nextCursor":null,"total":0}}`,
		`{"transactions":[],"pagination":{"pageSize":15,"total":0}}`,
	} {
		var page CustodyTransactionPage
		if err := json.Unmarshal([]byte(body), &page); err != nil {
			t.Fatalf("decode %s: %v", body, err)
		}
		if page.Pagination.NextCursor != "" {
			t.Errorf("decode %s: NextCursor = %q, want empty", body, page.Pagination.NextCursor)
		}
	}
}

// TestTransactionsService_List_GroupedAmount decodes an inline page literal:
// the sandbox listed a transaction with a comma-grouped amount, which must
// not fail the whole page (CD-55).
func TestTransactionsService_List_GroupedAmount(t *testing.T) {
	body := `{"transactions":[{"id":"a","amount":"5,490.00","networkFee":""}],"pagination":{"pageSize":15,"total":1}}`
	var page CustodyTransactionPage
	if err := json.Unmarshal([]byte(body), &page); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(page.Transactions) != 1 {
		t.Fatalf("got %d transactions, want 1", len(page.Transactions))
	}
	if got := page.Transactions[0].Amount.String(); got != "5490" {
		t.Errorf("Amount = %s, want 5490", got)
	}
}

func TestTransactionsService_List_APIError(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/transactions": {Status: http.StatusBadRequest},
	})

	page, err := NewService(client).List(context.Background(), CustodyTransactionListParams{})
	if !shared.IsValidation(err) {
		t.Errorf("IsValidation(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if page != nil {
		t.Errorf("page = %+v, want nil", page)
	}
	assertSendGet(t, server, "/business/transactions")
}

// TestSandboxListCustodyTransactions lists the last 30 days of custody
// transactions one at a time against the sandbox, which proves the server
// accepts the ISO date filters (CD-38), and follows NextCursor once when it
// is set. It changes no state and passes on an empty list. It logs only ID,
// Status and Token, never PartnerID, EndUserID or TravelRuleData.
func TestSandboxListCustodyTransactions(t *testing.T) {
	client := sandboxtest.Client(t)
	params := CustodyTransactionListParams{
		StartDate: time.Now().AddDate(0, 0, -30),
		EndDate:   time.Now(),
		PageSize:  1,
	}

	first := sandboxListPage(t, NewService(client), params, "first page")
	if first.Pagination.NextCursor == "" {
		t.Log("no NextCursor: the first page is the last page")
		return
	}

	params.Cursor = first.Pagination.NextCursor
	second := sandboxListPage(t, NewService(client), params, "second page")
	if len(first.Transactions) > 0 && len(second.Transactions) > 0 && second.Transactions[0].ID == first.Transactions[0].ID {
		t.Errorf("second page starts with %s, the first page's transaction", second.Transactions[0].ID)
	}
}

// TestSandboxListCustodyTransactions_NoFilters lists custody transactions
// against the sandbox with no filters and the server's default page size,
// the call that returned a comma-grouped amount (CD-55). It changes no
// state. It logs only the count and each ID, Status and Token, never
// PartnerID, EndUserID or TravelRuleData.
func TestSandboxListCustodyTransactions_NoFilters(t *testing.T) {
	client := sandboxtest.Client(t)

	page, err := NewService(client).List(t.Context(), CustodyTransactionListParams{})
	if err != nil {
		t.Fatalf("List: %s", sandboxtest.ErrorSummary(err))
	}
	t.Logf("List: %d transactions", len(page.Transactions))
	for _, transaction := range page.Transactions {
		t.Logf("List: ID %s, Status %s, Token %s", transaction.ID, transaction.Status, transaction.Token)
	}
}

// sandboxListPage lists one page with params, checks it holds at most one
// transaction and logs it under name.
func sandboxListPage(t *testing.T, service *Service, params CustodyTransactionListParams, name string) *CustodyTransactionPage {
	t.Helper()
	page, err := service.List(t.Context(), params)
	if err != nil {
		t.Fatalf("List %s: %s", name, sandboxtest.ErrorSummary(err))
	}
	t.Logf("List %s: %d transactions, PageSize %d, Total %d, NextCursor set %t",
		name, len(page.Transactions), page.Pagination.PageSize, page.Pagination.Total, page.Pagination.NextCursor != "")
	if len(page.Transactions) > 1 {
		t.Errorf("List %s: got %d transactions, want at most 1", name, len(page.Transactions))
	}
	for _, transaction := range page.Transactions {
		t.Logf("List %s: ID %s, Status %s, Token %s", name, transaction.ID, transaction.Status, transaction.Token)
	}
	return page
}
