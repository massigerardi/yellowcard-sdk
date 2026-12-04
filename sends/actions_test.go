package sends

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestSendsService_Accept(t *testing.T) {
	const wantURI = "/business/send/ba7d68a4-9fab-51f7-b56c-985d335bd709/accept"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"POST " + wantURI: {Status: http.StatusOK, Fixture: "spec/accept-send.json"},
	})

	send, err := NewService(client).Accept(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if err != nil {
		t.Fatal(err)
	}

	if send.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", send.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if send.Status != shared.StatusComplete {
		t.Errorf("Status = %q, want %q", send.Status, shared.StatusComplete)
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
}

func TestSendsService_Deny(t *testing.T) {
	const wantURI = "/business/send/ba7d68a4-9fab-51f7-b56c-985d335bd709/deny"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"POST " + wantURI: {Status: http.StatusOK, Fixture: "spec/deny-send.json"},
	})

	send, err := NewService(client).Deny(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if err != nil {
		t.Fatal(err)
	}

	if send.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", send.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if send.Status != shared.StatusComplete {
		t.Errorf("Status = %q, want %q", send.Status, shared.StatusComplete)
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
}

func TestSendsService_FailPendingLiquidity(t *testing.T) {
	const wantURI = "/business/send/ba7d68a4-9fab-51f7-b56c-985d335bd709/fail-pending-liquidity"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"POST " + wantURI: {Status: http.StatusOK, Fixture: "spec/fail-pending-liquidity-send.json"},
	})

	send, err := NewService(client).FailPendingLiquidity(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if err != nil {
		t.Fatal(err)
	}

	if send.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", send.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if send.Status != shared.StatusComplete {
		t.Errorf("Status = %q, want %q", send.Status, shared.StatusComplete)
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
}

// TestSendsService_FailPendingLiquidityInvalidState uses
// spec/send-invalid-state.json, the PaymentInvalidState 400 envelope that the
// payment twin also uses.
func TestSendsService_FailPendingLiquidityInvalidState(t *testing.T) {
	const wantURI = "/business/send/ba7d68a4-9fab-51f7-b56c-985d335bd709/fail-pending-liquidity"
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"POST " + wantURI: {Status: http.StatusBadRequest, Fixture: "spec/send-invalid-state.json"},
	})

	send, err := NewService(client).FailPendingLiquidity(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if send != nil {
		t.Errorf("send is not nil, want nil")
	}
	if !shared.IsInvalidState(err) {
		t.Errorf("IsInvalidState(%v) = false, want true", err)
	}
	if !shared.IsValidation(err) {
		t.Errorf("IsValidation(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Code != "PaymentInvalidState" {
		t.Errorf("StatusCode=%d Code=%q, want 400 and %q", apiErr.StatusCode, apiErr.Code, "PaymentInvalidState")
	}
}

func TestSendsService_ActionsRejectUnsafeID(t *testing.T) {
	methods := []struct {
		name string
		call func(*Service, string) (*shared.Payment, error)
	}{
		{"Accept", func(s *Service, id string) (*shared.Payment, error) {
			return s.Accept(context.Background(), id)
		}},
		{"Deny", func(s *Service, id string) (*shared.Payment, error) {
			return s.Deny(context.Background(), id)
		}},
		{"FailPendingLiquidity", func(s *Service, id string) (*shared.Payment, error) {
			return s.FailPendingLiquidity(context.Background(), id)
		}},
	}
	for _, method := range methods {
		for _, id := range []string{"", ".", ".."} {
			t.Run(method.name+"/"+id, func(t *testing.T) {
				client, server := fakeserver.New(t, map[string]fakeserver.Route{})

				send, err := method.call(NewService(client), id)
				if send != nil {
					t.Errorf("send is not nil, want nil")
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
