package transactions

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// assertAllGets checks that the fake server recorded exactly one GET per
// wantURIs entry, in order, with those exact request URIs.
func assertAllGets(t *testing.T, server *fakeserver.Server, wantURIs ...string) {
	t.Helper()
	requests := server.Recorded()
	if len(requests) != len(wantURIs) {
		t.Fatalf("recorded %d requests, want %d", len(requests), len(wantURIs))
	}
	for i, wantURI := range wantURIs {
		if requests[i].Method != http.MethodGet || requests[i].RequestURI != wantURI {
			t.Errorf("request %d = %s %s, want GET %s", i, requests[i].Method, requests[i].RequestURI, wantURI)
		}
	}
}

// TestTransactionsService_All_FollowsNextCursor serves
// spec/list-transactions.json, a page of one transaction whose nextCursor is
// set, for every request, so only the repeated-cursor stop (CD-60) would end
// the walk: the test breaks after 2 transactions, before that stop, and checks
// that the second request sent that cursor with the caller's other filters and
// that no third request went out.
func TestTransactionsService_All_FollowsNextCursor(t *testing.T) {
	client, server := fakeserver.New(t, listTransactionsRoute)

	var ids []string
	for transaction, err := range NewService(client).All(context.Background(), CustodyTransactionListParams{PageSize: 1}) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, transaction.ID)
		if len(ids) == 2 {
			break
		}
	}

	for i, id := range ids {
		if id != "c9a1e4f2-3b7d-4a6c-9e21-8f5b0c2d1a34" {
			t.Errorf("transaction %d ID = %q, want %q", i, id, "c9a1e4f2-3b7d-4a6c-9e21-8f5b0c2d1a34")
		}
	}
	assertAllGets(t, server,
		"/business/transactions?pageSize=1",
		"/business/transactions?cursor=eyJpZCI6IjEyMzkyMjdkIn0%3D&pageSize=1",
	)
}

func TestTransactionsService_All_StartsAtCallerCursor(t *testing.T) {
	client, server := fakeserver.New(t, listTransactionsRoute)

	for _, err := range NewService(client).All(context.Background(), CustodyTransactionListParams{Cursor: "caller-cursor"}) {
		if err != nil {
			t.Fatal(err)
		}
		break
	}

	assertAllGets(t, server, "/business/transactions?cursor=caller-cursor")
}

// TestTransactionsService_All_LastPageEndsWalk serves the sandbox response to
// an unused txHash, a page with no nextCursor (CD-38, CD-57).
func TestTransactionsService_All_LastPageEndsWalk(t *testing.T) {
	const txHash = "0x0000000000000000000000000000000000000000000000000000000000000000"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/transactions": {Status: http.StatusOK, Fixture: "sandbox/list-transactions-last-page.json"},
	})

	count := 0
	for _, err := range NewService(client).All(context.Background(), CustodyTransactionListParams{TransactionHash: txHash}) {
		if err != nil {
			t.Fatal(err)
		}
		count++
	}

	if count != 0 {
		t.Errorf("yielded %d transactions, want the page's 0", count)
	}
	assertAllGets(t, server, "/business/transactions?txHash="+txHash)
}

func TestTransactionsService_All_APIError(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/transactions": {Status: http.StatusBadRequest},
	})

	var errs []error
	for transaction, err := range NewService(client).All(context.Background(), CustodyTransactionListParams{}) {
		if err == nil {
			t.Fatalf("yielded transaction ID=%q, want only an error", transaction.ID)
		}
		if transaction.ID != "" {
			t.Errorf("transaction with the error has ID %q, want the zero value", transaction.ID)
		}
		errs = append(errs, err)
	}

	if len(errs) != 1 {
		t.Fatalf("yielded %d errors, want 1", len(errs))
	}
	var apiErr *shared.APIError
	if !errors.As(errs[0], &apiErr) {
		t.Fatal("errors.As(err, *APIError) = false, want true")
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
	}
	assertAllGets(t, server, "/business/transactions")
}

// maxAllYields bounds collectAll, so a walk that never ends fails the test
// instead of hanging it.
const maxAllYields = 5

// allYield is one transaction and error pair yielded by Service.All.
type allYield struct {
	transaction shared.CustodyTransaction
	err         error
}

// collectAll ranges over walk and returns every pair it yields, failing the
// test once it has yielded more than maxAllYields pairs.
func collectAll(t *testing.T, walk iter.Seq2[shared.CustodyTransaction, error]) []allYield {
	t.Helper()
	var yields []allYield
	for transaction, err := range walk {
		yields = append(yields, allYield{transaction: transaction, err: err})
		if len(yields) > maxAllYields {
			t.Fatalf("walk yielded more than %d pairs, want it to end", maxAllYields)
		}
	}
	return yields
}

// assertRepeatedCursorWalk checks that yields holds wantTransactions fixture
// transactions followed by exactly one ErrRepeatedCursor with the zero
// transaction.
func assertRepeatedCursorWalk(t *testing.T, yields []allYield, wantTransactions int) {
	t.Helper()
	if len(yields) != wantTransactions+1 {
		t.Fatalf("walk yielded %d pairs, want %d transactions and 1 error", len(yields), wantTransactions)
	}
	for i, yielded := range yields[:wantTransactions] {
		if yielded.err != nil {
			t.Fatalf("yield %d error = %v, want nil", i, yielded.err)
		}
		if yielded.transaction.ID != "c9a1e4f2-3b7d-4a6c-9e21-8f5b0c2d1a34" {
			t.Errorf("transaction %d ID = %q, want %q", i, yielded.transaction.ID, "c9a1e4f2-3b7d-4a6c-9e21-8f5b0c2d1a34")
		}
	}
	last := yields[wantTransactions]
	if !errors.Is(last.err, ErrRepeatedCursor) {
		t.Fatalf("last error = %v, want ErrRepeatedCursor", last.err)
	}
	var apiErr *shared.APIError
	if errors.As(last.err, &apiErr) {
		t.Error("errors.As(err, *APIError) = true, want false")
	}
	if !reflect.DeepEqual(last.transaction, shared.CustodyTransaction{}) {
		t.Errorf("transaction with the error = %+v, want the zero value", last.transaction)
	}
}

// TestTransactionsService_All_RepeatedCursorOnLaterPage serves
// spec/list-transactions.json for every request, so the second page is
// requested with its nextCursor and returns that same cursor (CD-60).
func TestTransactionsService_All_RepeatedCursorOnLaterPage(t *testing.T) {
	client, server := fakeserver.New(t, listTransactionsRoute)

	yields := collectAll(t, NewService(client).All(context.Background(), CustodyTransactionListParams{PageSize: 1}))

	assertRepeatedCursorWalk(t, yields, 2)
	assertAllGets(t, server,
		"/business/transactions?pageSize=1",
		"/business/transactions?cursor=eyJpZCI6IjEyMzkyMjdkIn0%3D&pageSize=1",
	)
}

// TestTransactionsService_All_RepeatedCallerCursor starts at the fixture's own
// nextCursor, so the first page already repeats the caller's cursor (CD-60).
func TestTransactionsService_All_RepeatedCallerCursor(t *testing.T) {
	client, server := fakeserver.New(t, listTransactionsRoute)

	yields := collectAll(t, NewService(client).All(context.Background(), CustodyTransactionListParams{Cursor: "eyJpZCI6IjEyMzkyMjdkIn0="}))

	assertRepeatedCursorWalk(t, yields, 1)
	assertAllGets(t, server, "/business/transactions?cursor=eyJpZCI6IjEyMzkyMjdkIn0%3D")
}

// TestSandboxAllCustodyTransactions walks a 30-day window with PageSize 2 and
// checks that All yields no duplicate ID and as many transactions as the
// Pagination.Total of one List call with the same filters (CD-38, CD-57). It
// logs only counts and duplicate IDs.
func TestSandboxAllCustodyTransactions(t *testing.T) {
	service := NewService(sandboxtest.Client(t))
	end := time.Now()
	params := CustodyTransactionListParams{StartDate: end.AddDate(0, 0, -30), EndDate: end, PageSize: 2}
	page, err := service.List(t.Context(), params)
	if err != nil {
		t.Fatalf("List: %s", sandboxtest.ErrorSummary(err))
	}

	ids := sandboxtest.CollectIDs(t, service.All(t.Context(), params), func(transaction shared.CustodyTransaction) string { return transaction.ID }, 0)

	t.Logf("pageSize=%d walked=%d total=%d", params.PageSize, len(ids), page.Pagination.Total)
	if duplicates := sandboxtest.DuplicateIDs(ids); len(duplicates) > 0 {
		t.Errorf("walk yielded duplicate IDs %v", duplicates)
	}
	if len(ids) != page.Pagination.Total {
		t.Errorf("walked %d transactions, want Pagination.Total %d", len(ids), page.Pagination.Total)
	}
}
