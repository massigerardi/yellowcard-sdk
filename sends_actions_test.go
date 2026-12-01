package yellowcard

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestSendsService_Accept(t *testing.T) {
	const wantURI = "/business/send/ba7d68a4-9fab-51f7-b56c-985d335bd709/accept"
	client, server := newFakeServer(t, map[string]fakeRoute{
		"POST " + wantURI: {status: http.StatusOK, fixture: "spec/accept-send.json"},
	})

	send, err := client.Sends.Accept(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if err != nil {
		t.Fatal(err)
	}

	if send.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", send.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if send.Status != StatusComplete {
		t.Errorf("Status = %q, want %q", send.Status, StatusComplete)
	}
	requests := server.recorded()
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
	client, server := newFakeServer(t, map[string]fakeRoute{
		"POST " + wantURI: {status: http.StatusOK, fixture: "spec/deny-send.json"},
	})

	send, err := client.Sends.Deny(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if err != nil {
		t.Fatal(err)
	}

	if send.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", send.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if send.Status != StatusComplete {
		t.Errorf("Status = %q, want %q", send.Status, StatusComplete)
	}
	requests := server.recorded()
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
	client, server := newFakeServer(t, map[string]fakeRoute{
		"POST " + wantURI: {status: http.StatusOK, fixture: "spec/fail-pending-liquidity-send.json"},
	})

	send, err := client.Sends.FailPendingLiquidity(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if err != nil {
		t.Fatal(err)
	}

	if send.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", send.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if send.Status != StatusComplete {
		t.Errorf("Status = %q, want %q", send.Status, StatusComplete)
	}
	requests := server.recorded()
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
	client, _ := newFakeServer(t, map[string]fakeRoute{
		"POST " + wantURI: {status: http.StatusBadRequest, fixture: "spec/send-invalid-state.json"},
	})

	send, err := client.Sends.FailPendingLiquidity(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if send != nil {
		t.Errorf("send is not nil, want nil")
	}
	if !IsInvalidState(err) {
		t.Errorf("IsInvalidState(%v) = false, want true", err)
	}
	if !IsValidation(err) {
		t.Errorf("IsValidation(%v) = false, want true", err)
	}
	var apiErr *APIError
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
		call func(*SendsService, string) (*Payment, error)
	}{
		{"Accept", func(s *SendsService, id string) (*Payment, error) {
			return s.Accept(context.Background(), id)
		}},
		{"Deny", func(s *SendsService, id string) (*Payment, error) {
			return s.Deny(context.Background(), id)
		}},
		{"FailPendingLiquidity", func(s *SendsService, id string) (*Payment, error) {
			return s.FailPendingLiquidity(context.Background(), id)
		}},
	}
	for _, method := range methods {
		for _, id := range []string{"", ".", ".."} {
			t.Run(method.name+"/"+id, func(t *testing.T) {
				client, server := newFakeServer(t, map[string]fakeRoute{})

				send, err := method.call(client.Sends, id)
				if send != nil {
					t.Errorf("send is not nil, want nil")
				}
				var validationErr *ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("err = %v, want *ValidationError", err)
				}
				if validationErr.Field != "id" {
					t.Errorf("Field = %q, want %q", validationErr.Field, "id")
				}
				if requests := server.recorded(); len(requests) != 0 {
					t.Errorf("recorded %d requests, want 0", len(requests))
				}
			})
		}
	}
}
