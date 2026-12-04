package sandboxtest

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// RandomReceiveUUID returns a random version 4 UUID in lowercase 8-4-4-4-12
// form, for a not-found probe that the API accepts as a well-formed ID.
func RandomReceiveUUID(t *testing.T) string {
	t.Helper()
	var uuid [16]byte
	if _, err := rand.Read(uuid[:]); err != nil {
		t.Fatal(err)
	}
	uuid[6] = uuid[6]&0x0f | 0x40
	uuid[8] = uuid[8]&0x3f | 0x80
	hexDigits := hex.EncodeToString(uuid[:])
	return hexDigits[0:8] + "-" + hexDigits[8:12] + "-" + hexDigits[12:16] + "-" + hexDigits[16:20] + "-" + hexDigits[20:32]
}

// ErrorSummary describes err for a sandbox log without its
// message: the status code and error code of a *shared.APIError, or the text of
// any other error.
func ErrorSummary(err error) string {
	var apiErr *shared.APIError
	if errors.As(err, &apiErr) {
		return fmt.Sprintf("HTTP %d %s", apiErr.StatusCode, apiErr.Code)
	}
	return err.Error()
}
