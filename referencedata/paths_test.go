package referencedata

import (
	"context"
	"net/http"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/transport"
)

func TestServicePaths_ReferenceData(t *testing.T) {
	tests := []struct {
		name       string
		call       func(ctx context.Context, client *transport.Client) error
		wantMethod string
		wantURI    string
	}{
		{
			name: "ReferenceData.ListRates",
			call: func(ctx context.Context, client *transport.Client) error {
				_, err := NewService(client).ListRates(ctx, RateListParams{Currency: "USD"})
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/rates?currency=USD",
		},
		{
			name: "ReferenceData.ListNetworks no country",
			call: func(ctx context.Context, client *transport.Client) error {
				_, err := NewService(client).ListNetworks(ctx, NetworkListParams{})
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/networks",
		},
		{
			name: "ReferenceData.ListNetworks country",
			call: func(ctx context.Context, client *transport.Client) error {
				_, err := NewService(client).ListNetworks(ctx, NetworkListParams{Country: "GH"})
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/networks?country=GH",
		},
		{
			name: "ReferenceData.ListNetworks country needing escape",
			call: func(ctx context.Context, client *transport.Client) error {
				_, err := NewService(client).ListNetworks(ctx, NetworkListParams{Country: "G&H="})
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/networks?country=G%26H%3D",
		},
		{
			name: "ReferenceData.ListChannels country",
			call: func(ctx context.Context, client *transport.Client) error {
				_, err := NewService(client).ListChannels(ctx, ChannelListParams{Country: "NG"})
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/channels?country=NG",
		},
		{
			name: "ReferenceData.ListChannels no country",
			call: func(ctx context.Context, client *transport.Client) error {
				_, err := NewService(client).ListChannels(ctx, ChannelListParams{})
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/channels",
		},
		{
			name: "ReferenceData.ListAccountBalances",
			call: func(ctx context.Context, client *transport.Client) error {
				_, err := NewService(client).ListAccountBalances(ctx)
				return err
			},
			wantMethod: http.MethodGet,
			wantURI:    "/business/account",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, captured := fakeserver.NewCaptureServer(t)
			if err := tt.call(context.Background(), client); err != nil {
				t.Fatal(err)
			}
			captured.Mu.Lock()
			defer captured.Mu.Unlock()
			if captured.Method != tt.wantMethod {
				t.Errorf("method = %s, want %s", captured.Method, tt.wantMethod)
			}
			if captured.RequestURI != tt.wantURI {
				t.Errorf("RequestURI = %s, want %s", captured.RequestURI, tt.wantURI)
			}
		})
	}
}
