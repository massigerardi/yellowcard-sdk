package webhooks

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/ambulando/yellowcard-sdk/internal/testkit"
)

// nonCanonicalVector is the vector whose body has spaces and unordered keys,
// so json.Marshal of its decoded map gives different bytes.
const nonCanonicalVector = "receive-failed-spaced-unordered"

type webhookVector struct {
	Name      string `json:"name"`
	Secret    string `json:"secret"`
	Body      string `json:"body"`
	Signature string `json:"signature"`
}

func loadWebhookVectors(t *testing.T) []webhookVector {
	t.Helper()
	data, err := os.ReadFile(testkit.Path(t, "testdata", "signing", "webhook-vectors.json"))
	if err != nil {
		t.Fatal(err)
	}
	var vectors []webhookVector
	if err := json.Unmarshal(data, &vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors) < 2 {
		t.Fatalf("got %d webhook vectors, want at least 2", len(vectors))
	}
	return vectors
}

func findWebhookVector(t *testing.T, name string) webhookVector {
	t.Helper()
	for _, vector := range loadWebhookVectors(t) {
		if vector.Name == name {
			return vector
		}
	}
	t.Fatalf("no webhook vector named %q", name)
	return webhookVector{}
}

func assertInvalidSignature(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("err = %v, want ErrInvalidSignature", err)
	}
}

func TestVerifyWebhookSignature_KnownAnswerVectors(t *testing.T) {
	for _, vector := range loadWebhookVectors(t) {
		t.Run(vector.Name, func(t *testing.T) {
			if err := VerifyWebhookSignature([]byte(vector.Body), vector.Signature, vector.Secret); err != nil {
				t.Errorf("VerifyWebhookSignature = %v, want nil", err)
			}
		})
	}
}

func TestVerifyWebhookSignature_BodyChangedOneByte(t *testing.T) {
	vector := findWebhookVector(t, nonCanonicalVector)
	body := []byte(vector.Body)
	body[len(body)/2] ^= 0x01
	assertInvalidSignature(t, VerifyWebhookSignature(body, vector.Signature, vector.Secret))
}

func TestVerifyWebhookSignature_ReMarshalledJSON(t *testing.T) {
	vector := findWebhookVector(t, nonCanonicalVector)
	var payload map[string]any
	if err := json.Unmarshal([]byte(vector.Body), &payload); err != nil {
		t.Fatal(err)
	}
	remarshalled, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(remarshalled, []byte(vector.Body)) {
		t.Fatal("re-marshalled body equals the raw body, want different bytes")
	}
	assertInvalidSignature(t, VerifyWebhookSignature(remarshalled, vector.Signature, vector.Secret))
}

func TestVerifyWebhookSignature_WrongSecret(t *testing.T) {
	vector := findWebhookVector(t, nonCanonicalVector)
	assertInvalidSignature(t, VerifyWebhookSignature([]byte(vector.Body), vector.Signature, vector.Secret+"x"))
}

func TestVerifyWebhookSignature_EmptyHeader(t *testing.T) {
	vector := findWebhookVector(t, nonCanonicalVector)
	assertInvalidSignature(t, VerifyWebhookSignature([]byte(vector.Body), "", vector.Secret))
}

func TestVerifyWebhookSignature_SignatureChangedOneCharacter(t *testing.T) {
	vector := findWebhookVector(t, nonCanonicalVector)
	assertInvalidSignature(t, VerifyWebhookSignature([]byte(vector.Body), changeFirstCharacter(vector.Signature), vector.Secret))
}

func TestVerifyWebhookSignature_EmptySecret(t *testing.T) {
	vector := findWebhookVector(t, nonCanonicalVector)
	err := VerifyWebhookSignature([]byte(vector.Body), vector.Signature, "")
	if err == nil {
		t.Fatal("VerifyWebhookSignature with an empty secret = nil, want an error")
	}
	if errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("err = %v, want an error other than ErrInvalidSignature", err)
	}
}

func TestVerifyWebhookSignature_ErrorsOmitSecretAndHeader(t *testing.T) {
	vector := findWebhookVector(t, nonCanonicalVector)
	body := []byte(vector.Body)
	tests := []struct {
		name      string
		signature string
		secret    string
	}{
		{"wrong secret", vector.Signature, vector.Secret + "x"},
		{"changed signature", changeFirstCharacter(vector.Signature), vector.Secret},
		{"empty secret", vector.Signature, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := VerifyWebhookSignature(body, test.signature, test.secret)
			if err == nil {
				t.Fatal("VerifyWebhookSignature = nil, want an error")
			}
			for _, value := range []string{vector.Secret, test.secret, test.signature} {
				if value != "" && strings.Contains(err.Error(), value) {
					t.Errorf("error %q contains a caller value", err.Error())
				}
			}
		})
	}
}

// changeFirstCharacter returns signature with its first character replaced by
// a different base64 character.
func changeFirstCharacter(signature string) string {
	replacement := "A"
	if strings.HasPrefix(signature, replacement) {
		replacement = "B"
	}
	return replacement + signature[1:]
}
