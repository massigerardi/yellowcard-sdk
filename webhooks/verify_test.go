package webhooks

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
)

// nonCanonicalVector is the vector whose body has spaces and unordered keys,
// so json.Marshal of its decoded map gives different bytes.
const nonCanonicalVector = "receive-failed-spaced-unordered"

// sandboxDeliveryKeyPlaceholder stands in for the key ID in the captured
// sandbox delivery's apiKey, so the repository holds no key ID.
const sandboxDeliveryKeyPlaceholder = "{{YC_API_KEY}}"

// sandboxDeliveryKeySHA256 is the hex SHA-256 of the key ID that signed the
// captured sandbox delivery. It tells that key apart from others without
// committing the key ID.
const sandboxDeliveryKeySHA256 = "e99933b6f1b5fd287a5813cd5c86adc7e41dc8c316820b5d5994c8fa66d21a76"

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

// loadSandboxDeliveryVector loads the delivery captured from the sandbox
// (CD-12). Its Secret is empty: the vector holds no secret, and its body's
// apiKey is sandboxDeliveryKeyPlaceholder.
func loadSandboxDeliveryVector(t *testing.T) webhookVector {
	t.Helper()
	data, err := os.ReadFile(testkit.Path(t, "testdata", "signing", "webhook-sandbox-delivery.json"))
	if err != nil {
		t.Fatal(err)
	}
	var vector webhookVector
	if err := json.Unmarshal(data, &vector); err != nil {
		t.Fatal(err)
	}
	return vector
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

// TestSandboxVerifyWebhookSignature verifies the delivery captured from the
// sandbox with the secret of the key that signed it, which pins the digest to
// YellowCard's (CD-12). It puts YC_API_KEY back in place of the placeholder,
// sends no request, and skips when .env.test holds a different key.
func TestSandboxVerifyWebhookSignature(t *testing.T) {
	apiKey, secretKey := sandboxtest.Credentials(t)
	keyHash := sha256.Sum256([]byte(apiKey))
	if hex.EncodeToString(keyHash[:]) != sandboxDeliveryKeySHA256 {
		t.Skip("sandbox test: the captured delivery was signed by a different key than YC_API_KEY; it verifies only with that key's .env.test")
	}
	vector := loadSandboxDeliveryVector(t)
	if strings.Count(vector.Body, sandboxDeliveryKeyPlaceholder) != 1 {
		t.Fatalf("captured delivery body must hold the placeholder %s exactly once", sandboxDeliveryKeyPlaceholder)
	}
	body := strings.Replace(vector.Body, sandboxDeliveryKeyPlaceholder, apiKey, 1)
	if err := VerifyWebhookSignature([]byte(body), vector.Signature, secretKey); err != nil {
		t.Errorf("VerifyWebhookSignature = %v, want nil", err)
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
