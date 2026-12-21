package strictid

import (
	"encoding/json"
	"errors"
	"math/rand"
	"strings"
	"testing"
)

// Properties and construction

func TestProperties(t *testing.T) {
	id, err := New(1337, 42, "P")
	if err != nil {
		t.Fatal(err)
	}
	if id.ShardNumber() != 1337 {
		t.Errorf("ShardNumber = %d, want 1337", id.ShardNumber())
	}
	if id.Identifier() != 42 {
		t.Errorf("Identifier = %d, want 42", id.Identifier())
	}
	if id.EntityKind() != "P" {
		t.Errorf("EntityKind = %q, want P", id.EntityKind())
	}
}

func TestSingleAndTwoCharEntityKind(t *testing.T) {
	for _, k := range []string{"P", "PL"} {
		id, err := New(0, 1, k)
		if err != nil {
			t.Fatalf("New(_,_,%q): %v", k, err)
		}
		if id.EntityKind() != k {
			t.Errorf("EntityKind = %q, want %q", id.EntityKind(), k)
		}
	}
}

// String format

func TestStringFormatPadding(t *testing.T) {
	single, _ := New(0, 1, "P")
	if !strings.HasPrefix(single.StringValue(), "P_") || strings.HasPrefix(single.StringValue(), "P__") {
		t.Errorf("single-char prefix: %q must start with exactly one underscore", single.StringValue())
	}
	legacy, _ := New(0, 1, "P", WithSeparatorMode(Legacy))
	if !strings.HasPrefix(legacy.StringValue(), "P__") {
		t.Errorf("legacy single-char prefix: %q must start with P__", legacy.StringValue())
	}
	two, _ := New(0, 1, "PL")
	if !strings.HasPrefix(two.StringValue(), "PL_") {
		t.Errorf("two-char prefix: %q must start with PL_", two.StringValue())
	}
}

func TestMinStringLength(t *testing.T) {
	id, _ := New(0, 0, "T")
	if len(id.StringValue()) < MinLength {
		t.Errorf("len(%q) = %d < %d", id.StringValue(), len(id.StringValue()), MinLength)
	}
}

func TestValidAlphabetCharacters(t *testing.T) {
	id, _ := New(1337, 99999, "H")
	valid := make(map[rune]bool)
	for _, r := range AllowedSymbols[:62] + "_" {
		valid[r] = true
	}
	for _, r := range id.StringValue() {
		if !valid[r] {
			t.Errorf("unexpected char %q in %q", r, id.StringValue())
		}
	}
}

// Round-trip through Parse

func TestRoundTrip(t *testing.T) {
	cases := []struct {
		shard, id int64
		kind      string
	}{
		{1337, 42, "P"},
		{999, 12345, "PL"},
		{0, 0, "T"},
		{0, MaxIdentifier, "T"},
		{1_000_000, 999_999, "P"},
		{999_999, 1_000_000, "P"},
		{1_234_567, 7_654_321, "P"},
		{1_000_000_000, 999_999_999, "PL"},
		{1_234_567_890, 9_876_543_210, "PL"},
		{1_000_000_000_000, 999_999_999_999, "T"},
		{1_234_567_890_123, 9_007_199_254_000_000, "T"},
	}
	for _, c := range cases {
		original, err := New(c.shard, c.id, c.kind)
		if err != nil {
			t.Fatalf("New(%d,%d,%q): %v", c.shard, c.id, c.kind, err)
		}
		restored, err := Parse(original.StringValue())
		if err != nil {
			t.Fatalf("Parse(%q): %v", original.StringValue(), err)
		}
		if restored != original {
			t.Errorf("round-trip mismatch: %+v vs %+v", restored, original)
		}
		if restored.ShardNumber() != c.shard || restored.Identifier() != c.id || restored.EntityKind() != c.kind {
			t.Errorf("round-trip field mismatch for %+v", c)
		}
	}
}

func TestRoundTripRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 1000; i++ {
		shard := rng.Int63n(10_000)
		identifier := rng.Int63n(MaxIdentifier + 1)
		kind := "X"
		if rng.Intn(2) == 0 {
			kind = "XY"
		}
		original, err := New(shard, identifier, kind)
		if err != nil {
			t.Fatalf("New(%d,%d,%q): %v", shard, identifier, kind, err)
		}
		restored, err := Parse(original.StringValue())
		if err != nil {
			t.Fatalf("Parse(%q): %v", original.StringValue(), err)
		}
		if restored != original {
			t.Fatalf("round-trip mismatch at %d: %+v vs %+v", i, restored, original)
		}
	}
}

// Equality and map-key usage

func TestEquality(t *testing.T) {
	a, _ := New(1, 2, "P")
	b, _ := New(1, 2, "P")
	if a != b {
		t.Error("equal IDs should be ==")
	}
	c, _ := New(1, 3, "P")
	if a == c {
		t.Error("different identifiers should differ")
	}
	d, _ := New(1, 2, "T")
	if a == d {
		t.Error("different entity kinds should differ")
	}
}

func TestUsableAsMapKey(t *testing.T) {
	id, _ := New(0, 1, "P")
	m := map[ID]string{id: "value"}
	if m[id] != "value" {
		t.Error("ID must be usable as map key")
	}
}

// Edge cases and errors

func TestErrorInvalidEntityPrefixLength(t *testing.T) {
	for _, k := range []string{"", "ABC"} {
		if _, err := New(0, 1, k); !errors.Is(err, ErrInvalidEntityPrefixLength) {
			t.Errorf("New(_,_,%q) err = %v, want ErrInvalidEntityPrefixLength", k, err)
		}
	}
}

func TestErrorTooBigIdentifier(t *testing.T) {
	if _, err := NewFromRawValues([3]int64{0, 0, MaxIdentifier + 1}, "P"); !errors.Is(err, ErrTooBigIdentifier) {
		t.Errorf("err = %v, want ErrTooBigIdentifier", err)
	}
}

func TestParseErrorSqidsOverflow(t *testing.T) {
	// A 20-'Z' body would overflow int64; canonical validation rejects it.
	overflow := "P__" + strings.Repeat("Z", 20)
	if _, err := Parse(overflow); !errors.Is(err, ErrParse) {
		t.Errorf("Parse(overflow) err = %v, want ErrParse", err)
	}
}

func TestParseErrorWrongRawValuesCount(t *testing.T) {
	// Encode 2 values instead of 3 and splice them in as the ID body.
	twoValueEncoded, err := defaultAlphabet.sqids.Encode([]uint64{1337, 42})
	if err != nil {
		t.Fatal(err)
	}
	fake := "X__" + twoValueEncoded
	if _, err := Parse(fake); !errors.Is(err, ErrInvalidInputRawValuesSize) {
		t.Errorf("Parse err = %v, want ErrInvalidInputRawValuesSize", err)
	}
}

func TestParseInvalidString(t *testing.T) {
	if _, err := Parse("!!!"); !errors.Is(err, ErrParse) {
		t.Errorf("Parse(!!!) err = %v, want ErrParse", err)
	}
}

// JSON (via TextMarshaler)

func TestJSONRoundTrip(t *testing.T) {
	original, _ := New(42, 1000, "H")
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded ID
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded != original {
		t.Errorf("json round-trip: %+v vs %+v", decoded, original)
	}
}

func TestJSONEncodesAsString(t *testing.T) {
	id, _ := New(0, 1, "P")
	data, err := json.Marshal(id)
	if err != nil {
		t.Fatal(err)
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatalf("expected JSON string, got %s: %v", data, err)
	}
	if s != id.StringValue() {
		t.Errorf("json = %q, want %q", s, id.StringValue())
	}
}

func TestJSONDecodeInvalidString(t *testing.T) {
	data, _ := json.Marshal("P__!!!")
	var id ID
	if err := json.Unmarshal(data, &id); err == nil {
		t.Error("expected error decoding invalid string")
	}
}

func TestStringerMatchesStringValue(t *testing.T) {
	id, _ := New(1337, 99, "U")
	if id.String() != id.StringValue() {
		t.Errorf("String() = %q, StringValue() = %q", id.String(), id.StringValue())
	}
}
