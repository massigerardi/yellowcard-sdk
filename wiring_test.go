package yellowcard

import (
	"reflect"
	"testing"
)

func TestReceivesService_WiredOnClient(t *testing.T) {
	client, err := New("api-key", "secret-key")
	if err != nil {
		t.Fatal(err)
	}
	if client.Receives == nil {
		t.Fatal("Receives is nil")
	}
	if unexportedField(client.Receives, "client").Pointer() != reflect.ValueOf(client.http).Pointer() {
		t.Error("Receives does not share the client's transport")
	}
}

func TestFeesService_WiredOnClient(t *testing.T) {
	client, err := New("api-key", "secret-key")
	if err != nil {
		t.Fatal(err)
	}
	if client.Fees == nil {
		t.Fatal("Fees is nil")
	}
	if unexportedField(client.Fees, "client").Pointer() != reflect.ValueOf(client.http).Pointer() {
		t.Error("Fees does not share the client's transport")
	}
}

func TestWebhooksService_WiredOnClient(t *testing.T) {
	client, err := New("api-key", "secret-key")
	if err != nil {
		t.Fatal(err)
	}
	if client.Webhooks == nil {
		t.Fatal("Webhooks is nil")
	}
	if unexportedField(client.Webhooks, "client").Pointer() != reflect.ValueOf(client.http).Pointer() {
		t.Error("Webhooks does not share the client's transport")
	}
}

func TestVaultsService_WiredOnClient(t *testing.T) {
	client, err := New("api-key", "secret-key")
	if err != nil {
		t.Fatal(err)
	}
	if client.Vaults == nil {
		t.Fatal("Vaults is nil")
	}
	if unexportedField(client.Vaults, "client").Pointer() != reflect.ValueOf(client.http).Pointer() {
		t.Error("Vaults does not share the client's transport")
	}
}

func TestTransactionsService_WiredOnClient(t *testing.T) {
	client, err := New("api-key", "secret-key")
	if err != nil {
		t.Fatal(err)
	}
	if client.Transactions == nil {
		t.Fatal("Transactions is nil")
	}
	if unexportedField(client.Transactions, "client").Pointer() != reflect.ValueOf(client.http).Pointer() {
		t.Error("Transactions does not share the client's transport")
	}
}

func TestPaymentsService_WiredOnClient(t *testing.T) {
	client, err := New("api-key", "secret-key")
	if err != nil {
		t.Fatal(err)
	}
	if client.Payments == nil {
		t.Fatal("Payments is nil")
	}
	checkPayoutCoreWiring(t, client, client.Payments,
		"/business/payments", "/business/payments/sequence-id/", "/business/payments/")
}

func TestSendsService_WiredOnClient(t *testing.T) {
	client, err := New("api-key", "secret-key")
	if err != nil {
		t.Fatal(err)
	}
	if client.Sends == nil {
		t.Fatal("Sends is nil")
	}
	checkPayoutCoreWiring(t, client, client.Sends,
		"/business/send", "/business/send/sequence-id/", "/business/sends/")
}

// checkPayoutCoreWiring fails the test unless the payout core of service
// shares the client's transport and holds exactly the three given path roots.
func checkPayoutCoreWiring(t *testing.T, client *Client, service any, basePath, sequenceIDPath, listPath string) {
	t.Helper()
	core := unexportedField(service, "core")
	if core.FieldByName("Client").Pointer() != reflect.ValueOf(client.http).Pointer() {
		t.Error("core does not share the client's transport")
	}
	paths := []struct {
		name     string
		actual   string
		expected string
	}{
		{"basePath", core.FieldByName("BasePath").String(), basePath},
		{"sequenceIDPath", core.FieldByName("SequenceIDPath").String(), sequenceIDPath},
		{"listPath", core.FieldByName("ListPath").String(), listPath},
	}
	for _, path := range paths {
		if path.actual != path.expected {
			t.Errorf("%s = %q, want %q", path.name, path.actual, path.expected)
		}
	}
}

// unexportedField returns the named unexported field of the struct service
// points to. The service packages do not export the transport or payout core
// that New wires, so these tests read them with reflection.
func unexportedField(service any, name string) reflect.Value {
	return reflect.ValueOf(service).Elem().FieldByName(name)
}
