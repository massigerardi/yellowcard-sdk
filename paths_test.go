package yellowcard

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// capturedRequest records the request line of the last request a capture server received.
type capturedRequest struct {
	mu         sync.Mutex
	Method     string
	RequestURI string
}

// newCaptureServer starts a server that records each request's method and
// RequestURI and answers 200 with the literal body null.
func newCaptureServer(t *testing.T) (*httptest.Server, *capturedRequest) {
	t.Helper()
	captured := &capturedRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.mu.Lock()
		captured.Method = r.Method
		captured.RequestURI = r.RequestURI
		captured.mu.Unlock()
		w.Write([]byte("null"))
	}))
	t.Cleanup(srv.Close)
	return srv, captured
}

func TestServicePaths_ReferenceData(t *testing.T) {
	tests := []struct {
		name       string
		call       func(ctx context.Context, client *httpClient) error
		wantMethod string
		wantURI    string
	}{
		{
			name: "ReferenceData.ListRates",
			call: func(ctx context.Context, client *httpClient) error {
				_, err := (&ReferenceDataService{client: client}).ListRates(ctx, RateListParams{Currency: "USD"})
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/rates?currency=USD",
		},
		{
			name: "ReferenceData.ListNetworks no country",
			call: func(ctx context.Context, client *httpClient) error {
				_, err := (&ReferenceDataService{client: client}).ListNetworks(ctx, NetworkListParams{})
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/networks",
		},
		{
			name: "ReferenceData.ListNetworks country",
			call: func(ctx context.Context, client *httpClient) error {
				_, err := (&ReferenceDataService{client: client}).ListNetworks(ctx, NetworkListParams{Country: "GH"})
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/networks?country=GH",
		},
		{
			name: "ReferenceData.ListNetworks country needing escape",
			call: func(ctx context.Context, client *httpClient) error {
				_, err := (&ReferenceDataService{client: client}).ListNetworks(ctx, NetworkListParams{Country: "G&H="})
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/networks?country=G%26H%3D",
		},
		{
			name: "ReferenceData.ListChannels country",
			call: func(ctx context.Context, client *httpClient) error {
				_, err := (&ReferenceDataService{client: client}).ListChannels(ctx, ChannelListParams{Country: "NG"})
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/channels?country=NG",
		},
		{
			name: "ReferenceData.ListChannels no country",
			call: func(ctx context.Context, client *httpClient) error {
				_, err := (&ReferenceDataService{client: client}).ListChannels(ctx, ChannelListParams{})
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/channels",
		},
		{
			name: "ReferenceData.ListAccountBalances",
			call: func(ctx context.Context, client *httpClient) error {
				_, err := (&ReferenceDataService{client: client}).ListAccountBalances(ctx)
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/account",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, captured := newCaptureServer(t)
			if err := tt.call(context.Background(), newTestHTTPClient(srv)); err != nil {
				t.Fatal(err)
			}
			captured.mu.Lock()
			defer captured.mu.Unlock()
			if captured.Method != tt.wantMethod {
				t.Errorf("method = %s, want %s", captured.Method, tt.wantMethod)
			}
			if captured.RequestURI != tt.wantURI {
				t.Errorf("RequestURI = %s, want %s", captured.RequestURI, tt.wantURI)
			}
		})
	}
}

func TestServicePaths_Receives(t *testing.T) {
	const id = "a/b c?d"
	tests := []struct {
		name       string
		call       func(ctx context.Context, payments *PaymentsService) error
		wantMethod string
		wantURI    string
	}{
		{
			name: "Create",
			call: func(ctx context.Context, payments *PaymentsService) error {
				_, err := payments.Create(ctx, ReceivePaymentRequest{})
				return err
			},
			wantMethod: http.MethodPost,
			wantURI:    "/business/receive",
		},
		{
			name: "Get",
			call: func(ctx context.Context, payments *PaymentsService) error {
				_, err := payments.Get(ctx, id)
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/receive/a%2Fb%20c%3Fd",
		},
		{
			name: "Accept",
			call: func(ctx context.Context, payments *PaymentsService) error {
				_, err := payments.Accept(ctx, id)
				return err
			},
			wantMethod: http.MethodPost,
			wantURI:    "/business/receive/a%2Fb%20c%3Fd/accept",
		},
		{
			name: "Deny",
			call: func(ctx context.Context, payments *PaymentsService) error {
				_, err := payments.Deny(ctx, id)
				return err
			},
			wantMethod: http.MethodPost,
			wantURI:    "/business/receive/a%2Fb%20c%3Fd/deny",
		},
		{
			name: "Cancel",
			call: func(ctx context.Context, payments *PaymentsService) error {
				_, err := payments.Cancel(ctx, id)
				return err
			},
			wantMethod: http.MethodPost,
			wantURI:    "/business/receive/a%2Fb%20c%3Fd/cancel",
		},
		{
			name: "Refund",
			call: func(ctx context.Context, payments *PaymentsService) error {
				_, err := payments.Refund(ctx, id)
				return err
			},
			wantMethod: http.MethodPost,
			wantURI:    "/business/receive/a%2Fb%20c%3Fd/refund",
		},
		{
			name: "GetBySequenceID",
			call: func(ctx context.Context, payments *PaymentsService) error {
				_, err := payments.GetBySequenceID(ctx, "seq/1 2")
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/receive/sequence-id/seq%2F1%202",
		},
		{
			name: "List with query",
			call: func(ctx context.Context, payments *PaymentsService) error {
				_, err := payments.List(ctx, ReceiveQuery{PerPage: 10, OrderBy: Desc})
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/receives/?orderBy=desc&perPage=10",
		},
		{
			name: "List without query",
			call: func(ctx context.Context, payments *PaymentsService) error {
				_, err := payments.List(ctx, ReceiveQuery{})
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/receives/",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, captured := newCaptureServer(t)
			payments := &PaymentsService{client: newTestHTTPClient(srv)}
			if err := tt.call(context.Background(), payments); err != nil {
				t.Fatal(err)
			}
			captured.mu.Lock()
			defer captured.mu.Unlock()
			if captured.Method != tt.wantMethod {
				t.Errorf("method = %s, want %s", captured.Method, tt.wantMethod)
			}
			if captured.RequestURI != tt.wantURI {
				t.Errorf("RequestURI = %s, want %s", captured.RequestURI, tt.wantURI)
			}
		})
	}
}
