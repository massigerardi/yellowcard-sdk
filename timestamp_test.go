package yellowcard

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

type timestampHolder struct {
	T Timestamp `json:"t"`
}

func decodeTimestamp(t *testing.T, input string) Timestamp {
	t.Helper()
	var holder timestampHolder
	if err := json.Unmarshal([]byte(input), &holder); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", input, err)
	}
	return holder.T
}

var wantTimestamp = time.Date(2026, 1, 2, 3, 4, 5, 678000000, time.UTC)

func TestTimestamp_DecodesUnixMillis(t *testing.T) {
	got := decodeTimestamp(t, `{"t":1767323045678}`)
	if !got.Equal(wantTimestamp) {
		t.Errorf("decode 1767323045678 = %v, want %v", got.Time, wantTimestamp)
	}
	if got.Location() != time.UTC {
		t.Errorf("Location() = %v, want UTC", got.Location())
	}

	epoch := decodeTimestamp(t, `{"t":0}`)
	if want := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC); !epoch.Equal(want) {
		t.Errorf("decode 0 = %v, want %v", epoch.Time, want)
	}
}

func TestTimestamp_DecodesNumericString(t *testing.T) {
	got := decodeTimestamp(t, `{"t":"1767323045678"}`)
	if !got.Equal(wantTimestamp) {
		t.Errorf(`decode "1767323045678" = %v, want %v`, got.Time, wantTimestamp)
	}
}

func TestTimestamp_DecodesISO8601(t *testing.T) {
	tests := []struct {
		input string
		want  time.Time
	}{
		{`"2026-01-02T03:04:05.678Z"`, wantTimestamp},
		{`"2026-01-02T03:04:05.678000Z"`, wantTimestamp},
		{`"2026-01-02T04:04:05.678+01:00"`, wantTimestamp},
		{`"2026-01-02T03:04:05Z"`, time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)},
	}
	for _, tt := range tests {
		got := decodeTimestamp(t, `{"t":`+tt.input+`}`)
		if !got.Equal(tt.want) {
			t.Errorf("decode %s = %v, want %v", tt.input, got.Time, tt.want)
		}
	}
}

func TestTimestamp_DecodesNullAsZero(t *testing.T) {
	got := decodeTimestamp(t, `{"t":null}`)
	if !got.IsZero() {
		t.Errorf("decode null = %v, want zero", got.Time)
	}
}

func TestTimestamp_RejectsInvalid(t *testing.T) {
	values := []string{`""`, `"not-a-date"`, `true`, `{}`, `1767323045678.5`}
	for _, value := range values {
		var timestamp Timestamp
		err := timestamp.UnmarshalJSON([]byte(value))
		if err == nil || !strings.HasPrefix(err.Error(), "yellowcard:") {
			t.Errorf("UnmarshalJSON(%s) error = %v, want yellowcard: prefix", value, err)
		}
	}
}

func TestTimestamp_EncodesRFC3339(t *testing.T) {
	encoded, err := json.Marshal(timestampHolder{T: Timestamp{wantTimestamp}})
	if err != nil {
		t.Fatalf("json.Marshal error = %v", err)
	}
	if got, want := string(encoded), `{"t":"2026-01-02T03:04:05.678Z"}`; got != want {
		t.Errorf("json.Marshal = %s, want %s", got, want)
	}
}
