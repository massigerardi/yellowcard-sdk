package yellowcard

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/shopspring/decimal"
)

type amountHolder struct {
	A Amount `json:"a"`
}

func decodeAmount(t *testing.T, input string) Amount {
	t.Helper()
	var holder amountHolder
	if err := json.Unmarshal([]byte(input), &holder); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", input, err)
	}
	return holder.A
}

func marshalAmount(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal error = %v", err)
	}
	return string(encoded)
}

func TestAmount_DecodesNumbersAndStrings(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{`{"a":100.50}`, "100.50"},
		{`{"a":"100.50"}`, "100.50"},
		{`{"a":1e3}`, "1e3"},
		{`{"a":"1e3"}`, "1e3"},
		{`{"a":"-12.34"}`, "-12.34"},
		{`{"a":0.000000000000000001}`, "0.000000000000000001"},
	}
	for _, tt := range tests {
		got := decodeAmount(t, tt.input)
		if want := decimal.RequireFromString(tt.want); !got.Equal(want) {
			t.Errorf("decode %s = %s, want %s", tt.input, got.Decimal, want)
		}
	}
}

func TestAmount_DecodesNullAsZero(t *testing.T) {
	got := decodeAmount(t, `{"a":null}`)
	if !got.IsZero() {
		t.Errorf("decode null = %s, want zero", got.Decimal)
	}
}

func TestAmount_RejectsInvalid(t *testing.T) {
	values := []string{`""`, `"abc"`, `true`, `{}`, `"1e999999999"`, `1e999999999`, `1e-999999999`}
	for _, value := range values {
		var holder amountHolder
		if err := json.Unmarshal([]byte(`{"a":`+value+`}`), &holder); err == nil {
			t.Errorf("json.Unmarshal(%s) error = nil, want error", value)
		}
		var amount Amount
		err := amount.UnmarshalJSON([]byte(value))
		if err == nil || !strings.HasPrefix(err.Error(), "yellowcard:") {
			t.Errorf("UnmarshalJSON(%s) error = %v, want yellowcard: prefix", value, err)
		}
	}
}

func TestAmount_RejectsHugeExponentWhateverTheGlobal(t *testing.T) {
	original := decimal.MaxDecodeExponent
	t.Cleanup(func() { decimal.MaxDecodeExponent = original })
	decimal.MaxDecodeExponent = 2000000000

	var holder amountHolder
	if err := json.Unmarshal([]byte(`{"a":"1e999999999"}`), &holder); err == nil {
		t.Errorf("json.Unmarshal error = nil, want error")
	}
}

func TestAmount_EncodesAsNumber(t *testing.T) {
	tests := []struct {
		value Amount
		want  string
	}{
		{Amount{decimal.RequireFromString("100.50")}, `{"a":100.5}`},
		{Amount{}, `{"a":0}`},
		{Amount{decimal.RequireFromString("1e3")}, `{"a":1000}`},
	}
	for _, tt := range tests {
		if got := marshalAmount(t, amountHolder{A: tt.value}); got != tt.want {
			t.Errorf("json.Marshal = %s, want %s", got, tt.want)
		}
	}

	type optional struct {
		B *Amount `json:"b,omitempty"`
	}
	if got := marshalAmount(t, optional{}); got != `{}` {
		t.Errorf("json.Marshal nil *Amount = %s, want {}", got)
	}
	if got := marshalAmount(t, optional{B: &Amount{}}); got != `{"b":0}` {
		t.Errorf(`json.Marshal zero *Amount = %s, want {"b":0}`, got)
	}
}

func TestAmount_PreservesPrecision(t *testing.T) {
	inputs := []string{
		`{"a":123456789012345678.123456789012345678}`,
		`{"a":0.000000000000000001}`,
	}
	for _, input := range inputs {
		if got := marshalAmount(t, amountHolder{A: decodeAmount(t, input)}); got != input {
			t.Errorf("decode then marshal %s = %s", input, got)
		}
	}
}

func TestAmount_EncodingIgnoresDecimalGlobals(t *testing.T) {
	trimTrailingZeros := decimal.TrimTrailingZeros
	useScientificNotation := decimal.UseScientificNotation
	marshalJSONWithoutQuotes := decimal.MarshalJSONWithoutQuotes
	t.Cleanup(func() {
		decimal.TrimTrailingZeros = trimTrailingZeros
		decimal.UseScientificNotation = useScientificNotation
		decimal.MarshalJSONWithoutQuotes = marshalJSONWithoutQuotes
	})
	decimal.TrimTrailingZeros = false
	decimal.UseScientificNotation = true
	decimal.MarshalJSONWithoutQuotes = true

	tests := []struct {
		input string
		want  string
	}{
		{`{"a":100.50}`, `{"a":100.5}`},
		{`{"a":1e3}`, `{"a":1000}`},
		{`{"a":1500}`, `{"a":1500}`},
	}
	for _, tt := range tests {
		if got := marshalAmount(t, amountHolder{A: decodeAmount(t, tt.input)}); got != tt.want {
			t.Errorf("decode then marshal %s = %s, want %s", tt.input, got, tt.want)
		}
	}
}

func TestAmount_LeavesDecimalGlobalsUnchanged(t *testing.T) {
	type globals struct {
		marshalJSONWithoutQuotes bool
		divisionPrecision        int
		trimTrailingZeros        bool
		useScientificNotation    bool
		maxDecodeExponent        int
	}
	snapshot := func() globals {
		return globals{
			decimal.MarshalJSONWithoutQuotes,
			decimal.DivisionPrecision,
			decimal.TrimTrailingZeros,
			decimal.UseScientificNotation,
			decimal.MaxDecodeExponent,
		}
	}
	before := snapshot()

	for _, input := range []string{`{"a":100.50}`, `{"a":"1e3"}`, `{"a":null}`} {
		marshalAmount(t, amountHolder{A: decodeAmount(t, input)})
	}

	if after := snapshot(); after != before {
		t.Errorf("decimal globals = %+v after use, want %+v", after, before)
	}
	if decimal.MarshalJSONWithoutQuotes {
		t.Errorf("decimal.MarshalJSONWithoutQuotes = true, want false")
	}
}
