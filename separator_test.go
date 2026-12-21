package strictid

import (
	"errors"
	"math/rand"
	"strings"
	"testing"
)

const (
	legacySingle = "P__zuYa75Z5"
	modernSingle = "P_zuYa75Z5"
	twoChar      = "PL_0mqtJaT7NR"
)

var allModes = []SeparatorMode{Modern, StrictModern, Legacy, StrictLegacy}

func TestSeparatorModeFlags(t *testing.T) {
	cases := []struct {
		mode                           SeparatorMode
		rendersLegacy, legacyOK, modOK bool
	}{
		{StrictModern, false, false, true},
		{Modern, false, true, true},
		{Legacy, true, true, true},
		{StrictLegacy, true, true, false},
	}
	for _, c := range cases {
		if c.mode.RendersLegacyPadding() != c.rendersLegacy || c.mode.AcceptsLegacy() != c.legacyOK || c.mode.AcceptsModern() != c.modOK {
			t.Errorf("%v: flags mismatch", c.mode)
		}
	}
	if Modern != 0 {
		t.Error("the zero SeparatorMode must be Modern, the default")
	}
}

func TestSeparatorRendering(t *testing.T) {
	for _, mode := range allModes {
		single, err := New(1337, 42, "P", WithSeparatorMode(mode))
		if err != nil {
			t.Fatal(err)
		}
		want := modernSingle
		if mode.RendersLegacyPadding() {
			want = legacySingle
		}
		if single.StringValue() != want {
			t.Errorf("%v: single = %q, want %q", mode, single, want)
		}
		double, _ := New(999, 12345, "PL", WithSeparatorMode(mode))
		if double.StringValue() != twoChar {
			t.Errorf("%v: two-char = %q, want %q", mode, double, twoChar)
		}
		// whatever a mode renders, that same mode reads back
		for _, id := range []ID{single, double} {
			back, err := Parse(id.StringValue(), WithSeparatorMode(mode))
			if err != nil || back != id {
				t.Errorf("%v: parse(%q) = %v, %v", mode, id, back, err)
			}
		}
	}
}

func TestSeparatorAcceptanceMatrix(t *testing.T) {
	for _, mode := range allModes {
		for _, c := range []struct {
			input    string
			accepted bool
		}{
			{legacySingle, mode.AcceptsLegacy()},
			{modernSingle, mode.AcceptsModern()},
			{twoChar, true}, // one format, not two
		} {
			id, err := Parse(c.input, WithSeparatorMode(mode))
			if c.accepted {
				if err != nil {
					t.Errorf("%v: Parse(%q): %v", mode, c.input, err)
					continue
				}
				if id.StringValue() != c.input {
					t.Errorf("%v: Parse(%q) rewrote the input to %q", mode, c.input, id)
				}
			} else if !errors.Is(err, ErrInvalidPrefixSeparator) {
				t.Errorf("%v: Parse(%q) err = %v, want ErrInvalidPrefixSeparator", mode, c.input, err)
			}
		}
	}
}

func TestSeparatorOverlongAlwaysRejected(t *testing.T) {
	for _, mode := range allModes {
		for _, in := range []string{"P___zuYa75Z5", "PL__0mqtJaT7NR"} {
			if _, err := Parse(in, WithSeparatorMode(mode)); !errors.Is(err, ErrInvalidPrefixSeparator) {
				t.Errorf("%v: Parse(%q) err = %v, want ErrInvalidPrefixSeparator", mode, in, err)
			}
		}
	}
}

func TestBothSpellingsAreOneIdentifier(t *testing.T) {
	legacy, _ := Parse(legacySingle, WithSeparatorMode(Legacy))
	modern, _ := Parse(modernSingle, WithSeparatorMode(Modern))
	if legacy.StringValue() == modern.StringValue() {
		t.Fatal("spellings must differ")
	}
	if !legacy.Equal(modern) || legacy.Key() != modern.Key() {
		t.Error("both spellings must be the same identifier under Equal and Key")
	}
	set := map[IdentityKey]int{legacy.Key(): 1}
	set[modern.Key()] = 2
	if len(set) != 1 {
		t.Errorf("Key must not produce phantom duplicates: %v", set)
	}

	// re-rendering a legacy identifier in the modern format
	normalized, err := NewFromRawValues(legacy.RawValues(), legacy.EntityKind(), WithSeparatorMode(Modern))
	if err != nil || normalized.StringValue() != modernSingle || !normalized.Equal(legacy) {
		t.Errorf("normalized = %v, %v", normalized, err)
	}
}

func TestDefaultModeReadsLegacyAndKeepsSpelling(t *testing.T) {
	id, err := Parse(legacySingle)
	if err != nil || id.StringValue() != legacySingle {
		t.Fatalf("Parse(legacy) = %v, %v", id, err)
	}
	// text round-trip must not silently rewrite stored identifiers
	text, _ := id.MarshalText()
	var back ID
	if err := back.UnmarshalText(text); err != nil || string(text) != legacySingle || back != id {
		t.Errorf("text round-trip = %q, %v, %v", text, back, err)
	}
}

func TestIDOfHonoursMode(t *testing.T) {
	legacy, _ := New(1, 1, "P", WithSeparatorMode(Legacy))
	modern, _ := New(1, 1, "P", WithSeparatorMode(Modern))
	fromLegacy, err := ParseIDOf[Page](legacy.StringValue(), WithSeparatorMode(Modern))
	if err != nil || fromLegacy.StringValue() != legacy.StringValue() {
		t.Fatalf("ParseIDOf legacy = %v, %v", fromLegacy, err)
	}
	fromModern, _ := ParseIDOf[Page](modern.StringValue())
	if !fromLegacy.Equal(fromModern) {
		t.Error("IDOf spellings must be equal under Equal")
	}
	if _, err := ParseIDOf[Page](legacy.StringValue(), WithSeparatorMode(StrictModern)); !errors.Is(err, ErrInvalidPrefixSeparator) {
		t.Errorf("err = %v, want ErrInvalidPrefixSeparator", err)
	}
}

func TestCrossModeAcceptanceRandom(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	for i := 0; i < 20; i++ {
		shard := r.Int63n(10_000_000)
		identifier := r.Int63n(MaxIdentifier + 1)
		for _, kind := range []string{"X", "XY"} {
			for _, writer := range allModes {
				id, err := New(shard, identifier, kind, WithSeparatorMode(writer))
				if err != nil {
					t.Fatal(err)
				}
				for _, reader := range allModes {
					accepted := true
					if len(kind) == 1 {
						accepted = reader.AcceptsModern()
						if writer.RendersLegacyPadding() {
							accepted = reader.AcceptsLegacy()
						}
					}
					parsed, err := Parse(id.StringValue(), WithSeparatorMode(reader))
					if (err == nil) != accepted {
						t.Fatalf("writer %v -> reader %v, kind %q: err = %v", writer, reader, kind, err)
					}
					if err == nil && (parsed != id || parsed.ShardNumber() != shard || parsed.Identifier() != identifier) {
						t.Fatalf("writer %v -> reader %v: %v != %v", writer, reader, parsed, id)
					}
				}
			}
		}
	}
}

func TestMalformedInputRejectedInEveryMode(t *testing.T) {
	inputs := []string{
		"", "_", "__", "___", "P", "PL", "P_", "P__", "P___", "_P", "__P",
		"P_x", "P__x", "P___x", "PL_x", "PL__x", "ABC_xyz", "ABCD__xyz", "!!!", "P__!!!",
		"_U", "_U_", "_UU_x", "P" + strings.Repeat("_", 40) + "zuYa75Z5",
	}
	for _, mode := range allModes {
		for _, in := range inputs {
			if _, err := Parse(in, WithSeparatorMode(mode)); err == nil {
				t.Errorf("Parse(%q, %v) must fail", in, mode)
			}
		}
	}
}
