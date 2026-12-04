package fakeserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/internal/transport"
	"github.com/massigerardi/yellowcard-sdk/referencedata"
)

func TestFakeServer_ServesFixtureToSignedClient(t *testing.T) {
	client, server := New(t, map[string]Route{
		"GET /business/account": {Status: http.StatusOK, Fixture: "spec/get-account.json"},
	})

	accounts, err := referencedata.NewService(client).ListAccountBalances(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	fixtureBytes, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "get-account.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[string]any
	if err := json.Unmarshal(fixtureBytes, &fixture); err != nil {
		t.Fatal(err)
	}
	fixtureAccounts, ok := fixture["accounts"].([]any)
	if !ok || len(fixtureAccounts) == 0 {
		t.Fatalf("fixture accounts = %v, want a non-empty array", fixture["accounts"])
	}
	firstAccount, ok := fixtureAccounts[0].(map[string]any)
	if !ok {
		t.Fatalf("fixture accounts[0] = %v, want an object", fixtureAccounts[0])
	}
	wantCurrency, ok := firstAccount["currency"].(string)
	if !ok {
		t.Fatalf("fixture accounts[0].currency = %v, want a string", firstAccount["currency"])
	}
	found := false
	for _, account := range accounts {
		if account.Currency == wantCurrency {
			found = true
		}
	}
	if !found {
		t.Errorf("accounts = %+v, want one with Currency %q", accounts, wantCurrency)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/business/account" {
		t.Errorf("request = %s %s, want GET /business/account", requests[0].Method, requests[0].RequestURI)
	}
}

func TestFakeServer_ReferenceSignerMatchesVectors(t *testing.T) {
	vectorBytes, err := os.ReadFile(testkit.Path(t, "testdata", "signing", "vectors.json"))
	if err != nil {
		t.Fatal(err)
	}
	var vectors []struct {
		Name      string `json:"name"`
		Secret    string `json:"secret"`
		Timestamp string `json:"timestamp"`
		Method    string `json:"method"`
		Path      string `json:"path"`
		Body      string `json:"body"`
		Signature string `json:"signature"`
	}
	if err := json.Unmarshal(vectorBytes, &vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors) != 6 {
		t.Fatalf("got %d vectors, want 6", len(vectors))
	}

	for _, vector := range vectors {
		t.Run(vector.Name, func(t *testing.T) {
			got := RefSign(vector.Secret, vector.Timestamp, vector.Method, vector.Path, []byte(vector.Body))
			if got != vector.Signature {
				t.Errorf("RefSign = %q, want %q", got, vector.Signature)
			}
		})
	}
}

func TestFakeServer_RejectsTamperedSignature(t *testing.T) {
	var reports []string
	handler := NewHandler(func(format string, args ...any) {
		reports = append(reports, fmt.Sprintf(format, args...))
	}, map[string]Route{
		"GET /business/account": {Status: http.StatusOK, Fixture: "spec/get-account.json"},
	})

	req := signedFakeRequest(t, http.MethodGet, "/business/account", nil)
	req.Header.Set("Authorization", req.Header.Get("Authorization")+"A")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	if len(reports) != 1 {
		t.Fatalf("reports = %q, want exactly one", reports)
	}
	if !strings.Contains(reports[0], "signature") {
		t.Errorf("report = %q, want it to mention the signature", reports[0])
	}
}

func TestFakeServer_RejectsUnknownAndSuffixRoutes(t *testing.T) {
	var reports []string
	handler := NewHandler(func(format string, args ...any) {
		reports = append(reports, fmt.Sprintf(format, args...))
	}, map[string]Route{
		"GET /business/sends/": {Status: http.StatusOK},
	})

	tests := []struct {
		target      string
		wantStatus  int
		wantReports int
	}{
		{"/business/sends/abc", http.StatusNotFound, 1},
		{"/business/sends", http.StatusNotFound, 1},
		{"/business/sends/", http.StatusOK, 0},
	}
	for _, test := range tests {
		reports = nil
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, signedFakeRequest(t, http.MethodGet, test.target, nil))
		if recorder.Code != test.wantStatus {
			t.Errorf("GET %s status = %d, want %d", test.target, recorder.Code, test.wantStatus)
		}
		if len(reports) != test.wantReports {
			t.Errorf("GET %s reports = %q, want %d", test.target, reports, test.wantReports)
		}
	}
}

func TestFakeServer_VerifiesBodylessPOST(t *testing.T) {
	var reports []string
	handler := NewHandler(func(format string, args ...any) {
		reports = append(reports, fmt.Sprintf(format, args...))
	}, map[string]Route{
		"POST /business/receive/r-1/accept": {Status: http.StatusOK},
	})

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, signedFakeRequest(t, http.MethodPost, "/business/receive/r-1/accept", nil))
	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if len(reports) != 0 {
		t.Errorf("reports = %q, want none", reports)
	}

	reports = nil
	req := signedFakeRequest(t, http.MethodPost, "/business/receive/r-1/accept", nil)
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(httptest.NewRecorder(), req)
	if len(reports) != 1 || !strings.Contains(reports[0], "Content-Type") {
		t.Errorf("reports = %q, want one about Content-Type", reports)
	}
}

func TestFakeServer_VerifiesPOSTWithBody(t *testing.T) {
	client, server := New(t, map[string]Route{
		"POST /business/payments": {Status: http.StatusOK},
	})
	sent := map[string]any{"sequenceId": "seq-1", "amount": 100.5}

	if err := client.Post(context.Background(), "/business/payments", sent, nil); err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	var got map[string]any
	if err := json.Unmarshal(requests[0].Body, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, sent) {
		t.Errorf("body = %v, want %v", got, sent)
	}
}

func TestFakeServer_ExcludesQueryFromSignedPath(t *testing.T) {
	var reports []string
	handler := NewHandler(func(format string, args ...any) {
		reports = append(reports, fmt.Sprintf(format, args...))
	}, map[string]Route{
		"GET /business/channels": {Status: http.StatusOK},
	})

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, signedFakeRequest(t, http.MethodGet, "/business/channels?country=NG", nil))
	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if len(reports) != 0 {
		t.Errorf("reports = %q, want none", reports)
	}
}

func TestFakeServer_RecordsRequestsInOrder(t *testing.T) {
	client, server := New(t, map[string]Route{
		"GET /business/account":  {Status: http.StatusOK, Fixture: "spec/get-account.json"},
		"GET /business/networks": {Status: http.StatusOK},
	})

	if err := client.Get(context.Background(), "/business/account", nil); err != nil {
		t.Fatal(err)
	}
	if err := client.Get(context.Background(), "/business/networks", nil); err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 2 {
		t.Fatalf("recorded %d requests, want 2", len(requests))
	}
	if requests[0].RequestURI != "/business/account" || requests[1].RequestURI != "/business/networks" {
		t.Errorf("recorded order = %s, %s; want /business/account, /business/networks", requests[0].RequestURI, requests[1].RequestURI)
	}
}

// signedFakeRequest builds a server-side request for target, signed by RefSign
// with the fake credentials over the path part of target (never the query),
// with an SDK User-Agent and no Content-Type.
func signedFakeRequest(t *testing.T, method, target string, body []byte) *http.Request {
	t.Helper()
	req := httptest.NewRequest(method, target, bytes.NewReader(body))
	path, _, _ := strings.Cut(target, "?")
	timestamp := time.Now().UTC().Format(transport.TimestampLayout)
	req.Header.Set("X-YC-Timestamp", timestamp)
	req.Header.Set("Authorization", "YcHmacV1 "+APIKey+":"+RefSign(SecretKey, timestamp, method, path, body))
	req.Header.Set("User-Agent", transport.UserAgent)
	return req
}
