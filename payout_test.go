package yellowcard

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// payoutAccepts returns the Accept methods of the payments and sends services
// of client, keyed by service name. Each one is the payout core's bodyless
// action POST with the accept action, the only way this package reaches the
// unexported cores.
func payoutAccepts(client *Client) map[string]func(ctx context.Context, id string) (*shared.Payment, error) {
	return map[string]func(ctx context.Context, id string) (*shared.Payment, error){"payments": client.Payments.Accept, "sends": client.Sends.Accept}
}

func TestPayoutCore_ActionSendsBodylessSignedPost(t *testing.T) {
	routes := map[string]string{
		"payments": "/business/payments/a%2Fb%20c%3Fd/accept",
		"sends":    "/business/send/a%2Fb%20c%3Fd/accept",
	}
	for name, wantURI := range routes {
		t.Run(name, func(t *testing.T) {
			client, server := newFakeServer(t, map[string]fakeserver.Route{
				"POST " + wantURI: {Status: http.StatusOK, Fixture: "spec/get-send.json"},
			})

			payment, err := payoutAccepts(client)[name](context.Background(), "a/b c?d")
			if err != nil {
				t.Fatal(err)
			}

			if payment.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
				t.Errorf("ID = %q, want %q", payment.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
			}
			if payment.SequenceID != "INV-2026-00042" {
				t.Errorf("SequenceID = %q, want %q", payment.SequenceID, "INV-2026-00042")
			}
			if payment.Status != shared.StatusComplete {
				t.Errorf("Status = %q, want %q", payment.Status, shared.StatusComplete)
			}
			if !payment.Amount.Equal(decimal.NewFromInt(100)) {
				t.Errorf("Amount = %s, want 100", payment.Amount)
			}

			requests := server.Recorded()
			if len(requests) != 1 {
				t.Fatalf("recorded %d requests, want 1", len(requests))
			}
			if requests[0].Method != http.MethodPost || requests[0].RequestURI != wantURI {
				t.Errorf("request = %s %s, want POST %s", requests[0].Method, requests[0].RequestURI, wantURI)
			}
			if len(requests[0].Body) != 0 {
				t.Errorf("body = %q, want empty", requests[0].Body)
			}
			if contentType := requests[0].Header.Get("Content-Type"); contentType != "" {
				t.Errorf("Content-Type = %q, want none", contentType)
			}
		})
	}
}

func TestPayoutCore_ActionRejectsUnsafeID(t *testing.T) {
	for _, name := range []string{"payments", "sends"} {
		for _, id := range []string{"", ".", ".."} {
			t.Run(name+"/"+id, func(t *testing.T) {
				client, server := newFakeServer(t, map[string]fakeserver.Route{})

				payment, err := payoutAccepts(client)[name](context.Background(), id)
				if payment != nil {
					t.Error("payment is not nil")
				}
				var validationErr *shared.ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("err = %v, want *ValidationError", err)
				}
				if validationErr.Field != "id" {
					t.Errorf("Field = %q, want %q", validationErr.Field, "id")
				}
				if requests := server.Recorded(); len(requests) != 0 {
					t.Errorf("recorded %d requests, want 0", len(requests))
				}
			})
		}
	}
}

func TestPayoutServices_FormattersHideCredentials(t *testing.T) {
	client, err := New(testkit.RedactTestAPIKey, testkit.RedactTestSecretKey, WithBaseURL("https://api.yellowcard.io"))
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]any{
		"*payments.Service": client.Payments,
		"payments.Service":  *client.Payments,
		"*sends.Service":    client.Sends,
		"sends.Service":     *client.Sends,
	}
	for name, value := range values {
		for formatter, output := range testkit.RedactionOutputs(value) {
			if strings.Contains(output, "SENTINEL") {
				t.Errorf("%s output of %s contains a credential", formatter, name)
			}
		}
	}
}
