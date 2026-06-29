package strictid

import (
	"testing"

	"github.com/google/uuid"
)

// Golden vectors with hardcoded expected strings. They pin down the canonical encoding
// (alphabet, minimum length, sqids algorithm) so the output cannot drift unnoticed.

func TestGoldenAlphabet(t *testing.T) {
	if Alphabet != "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz" {
		t.Fatalf("alphabet mismatch: %q", Alphabet)
	}
	if AlphabetSize != 62 {
		t.Fatalf("alphabet size = %d, want 62", AlphabetSize)
	}
	if MinLength != 6 {
		t.Fatalf("minLength = %d, want 6", MinLength)
	}
	if MaxIdentifier != 9_007_199_254_740_991 {
		t.Fatalf("maxIdentifier = %d", MaxIdentifier)
	}
}

func TestGoldenBytesSum(t *testing.T) {
	cases := map[string]int64{
		"H": 72, "PL": 156, "P": 80, "T": 84, "U": 85, "_U": 180, "_X": 183,
	}
	for k, want := range cases {
		if got := bytesSum(k); got != want {
			t.Errorf("bytesSum(%q) = %d, want %d", k, got, want)
		}
	}
}

func TestGoldenIDs(t *testing.T) {
	type vec struct {
		shard, id int64
		kind      string
		str       string
		raw       [3]int64
	}
	vecs := []vec{
		{0, 0, "T", "T__wsVco91", [3]int64{0, 84, 0}},
		{0, 1, "P", "P__mfWECMA", [3]int64{0, 80, 1}},
		{0, 9007199254740991, "T", "T__3TE4dHokVx6vKvb", [3]int64{0, 84, 9007199254740991}},
		{1000000, 999999, "P", "P__CfTFObGXeZxrN", [3]int64{1000000, 80, 999999}},
		{1234567890123, 9007199254000000, "T", "T__M2p1Twud4ecYeDQ45tsLf", [3]int64{1234567890123, 84, 9007199254000000}},
		{1234567890, 9876543210, "PL", "PL_lDm0uwOeWd1aU9uIj", [3]int64{1234567890, 156, 9876543210}},
		{1337, 42, "P", "P__zuYa75Z5", [3]int64{1337, 80, 42}},
		{1337, 99999, "H", "H__rTBmQRi9v2", [3]int64{1337, 72, 99999}},
		{42, 1000, "H", "H__kCzaLTO5", [3]int64{42, 72, 1000}},
		{999, 12345, "PL", "PL_0mqtJaT7NR", [3]int64{999, 156, 12345}},
	}
	for _, v := range vecs {
		got, err := New(v.shard, v.id, v.kind)
		if err != nil {
			t.Fatalf("New(%d,%d,%q): %v", v.shard, v.id, v.kind, err)
		}
		if got.StringValue() != v.str {
			t.Errorf("New(%d,%d,%q).StringValue() = %q, want %q", v.shard, v.id, v.kind, got.StringValue(), v.str)
		}
		if got.RawValues() != v.raw {
			t.Errorf("New(%d,%d,%q).RawValues() = %v, want %v", v.shard, v.id, v.kind, got.RawValues(), v.raw)
		}
		// and parsing back must yield the same triple
		parsed, err := Parse(v.str)
		if err != nil {
			t.Fatalf("Parse(%q): %v", v.str, err)
		}
		if parsed != got {
			t.Errorf("Parse(%q) != New(...): %+v vs %+v", v.str, parsed, got)
		}
	}
}

func TestGoldenExternalUUID(t *testing.T) {
	type vec struct {
		uuidStr string
		str     string
		raw     [3]int64
	}
	vecs := []vec{
		{"00000000-0000-0000-0000-000000000000", "_U_brd1jN", [3]int64{0, 0, 0}},
		{"017f22e2-79b0-7cc3-a8c4-dc0c0c07398f", "_U_yE7ZdlvmErxz0ODyLoChboOa", [3]int64{6495697866464582, 24520, 1367844206360975}},
		{"f47ac10b-58cc-4372-b567-0e02b2c3d479", "_U_fa33IoDBnFpwLjvPyqgSHXkrU", [3]int64{2351607909684651, 4005552, 1985729588876409}},
		{"ffffffff-ffff-ffff-ffff-ffffffffffff", "_U_p1p4dV0i05G18w7WxpsHE3G3w", [3]int64{9007199254740991, 4194303, 9007199254740991}},
	}
	for _, v := range vecs {
		u := uuid.MustParse(v.uuidStr)
		if got := pack(u); got != v.raw {
			t.Errorf("pack(%s) = %v, want %v", v.uuidStr, got, v.raw)
		}
		id, err := NewExternalUUID(u)
		if err != nil {
			t.Fatalf("NewExternalUUID(%s): %v", v.uuidStr, err)
		}
		if id.StringValue() != v.str {
			t.Errorf("NewExternalUUID(%s).StringValue() = %q, want %q", v.uuidStr, id.StringValue(), v.str)
		}
		back, ok := id.ExternalUUID()
		if !ok || back != u {
			t.Errorf("ExternalUUID round-trip failed for %s: got %s ok=%v", v.uuidStr, back, ok)
		}
	}
}
