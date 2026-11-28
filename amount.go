package yellowcard

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/shopspring/decimal"
)

// maxAmountExponent bounds the decimal exponent magnitude an Amount accepts on
// decode, independently of decimal.MaxDecodeExponent.
const maxAmountExponent = 10000

// Amount is a decimal money value. It wraps shopspring/decimal so amounts
// never pass through float64.
//
// Amount decodes a JSON number or a JSON string holding a decimal (CD-9), and
// JSON null decodes to zero. An empty string is a decode error, and so is a
// value whose exponent magnitude exceeds 10000. Amount always encodes as a
// bare JSON number with trailing fractional zeros removed (100.50 encodes as
// 100.5) and every significant digit kept. Encoding and decoding do not depend
// on any decimal package setting.
//
// Optional amounts are *Amount with omitempty.
type Amount struct{ decimal.Decimal }

// MarshalJSON encodes the amount as a bare JSON number without trailing
// fractional zeros or scientific notation.
func (a Amount) MarshalJSON() ([]byte, error) {
	normalized := a.Normalize()
	places := max(0, -normalized.Exponent())
	return []byte(normalized.StringFixed(places)), nil
}

// UnmarshalJSON decodes a JSON number, a JSON string holding a decimal, or
// null (zero).
func (a *Amount) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*a = Amount{}
		return nil
	}
	text := string(data)
	if bytes.HasPrefix(data, []byte(`"`)) {
		if err := json.Unmarshal(data, &text); err != nil {
			return fmt.Errorf("yellowcard: invalid amount %s: %w", data, err)
		}
	}
	value, err := decimal.NewFromString(text)
	if err != nil {
		return fmt.Errorf("yellowcard: invalid amount %s: %w", data, err)
	}
	if exponent := value.Exponent(); exponent > maxAmountExponent || exponent < -maxAmountExponent {
		return fmt.Errorf("yellowcard: invalid amount %s: exponent %d exceeds %d", data, exponent, maxAmountExponent)
	}
	a.Decimal = value
	return nil
}
