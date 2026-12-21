package strictid

import (
	"errors"
	"strings"
	"testing"
)

func TestNewAlphabetValidation(t *testing.T) {
	cases := []struct {
		name, symbols string
		want          error
	}{
		{"too few", "ab", ErrTooFewSymbols},
		{"empty", "", ErrTooFewSymbols},
		{"duplicates", "abca", ErrDuplicateSymbols},
		{"underscore", "ab_c", ErrReservedSeparatorSymbol},
		{"non-ASCII", "abcй", ErrNonASCIISymbols},
		{"emoji", "abc😀", ErrNonASCIISymbols},
		{"space", "ab c", ErrNonPrintableSymbols},
		{"control", "ab\x01c", ErrNonPrintableSymbols},
		{"newline", "ab\nc", ErrNonPrintableSymbols},
		{"ok smallest", "abc", nil},
		{"ok hex", "0123456789abcdef", nil},
		{"ok widest", AllowedSymbols, nil},
		{"ok unreserved", DefaultAlphabet().String() + "-.~", nil},
	}
	for _, c := range cases {
		a, err := NewAlphabet(c.symbols)
		if !errors.Is(err, c.want) && !(c.want == nil && err == nil) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
		if err == nil && a.String() != c.symbols {
			t.Errorf("%s: String() = %q", c.name, a)
		}
	}
}

func TestAllowedSymbols(t *testing.T) {
	if len(AllowedSymbols) != 93 || MaxAlphabetSize != 93 {
		t.Errorf("len = %d, want 93", len(AllowedSymbols))
	}
	if strings.ContainsAny(AllowedSymbols, "_ ") {
		t.Error("AllowedSymbols must not contain a space or an underscore")
	}
	if !strings.HasPrefix(AllowedSymbols, DefaultAlphabet().String()) {
		t.Error("the first 62 allowed symbols must be the default alphabet")
	}
}

func TestShuffledIsDeterministicPermutation(t *testing.T) {
	a := DefaultAlphabet().Shuffled("seed")
	b := DefaultAlphabet().Shuffled("seed")
	if !a.Equal(b) {
		t.Error("same seed must give the same order")
	}
	if a.Equal(DefaultAlphabet()) || a.Equal(DefaultAlphabet().Shuffled("other")) {
		t.Error("different seeds must give different orders")
	}
	if a.Len() != 62 {
		t.Errorf("len = %d", a.Len())
	}
	for _, r := range DefaultAlphabet().String() {
		if !strings.ContainsRune(a.String(), r) {
			t.Errorf("symbol %q lost by the permutation", r)
		}
	}
	if DefaultAlphabet().String() != "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz" {
		t.Error("Shuffled must not mutate its receiver")
	}
}

func TestAlphabetRoundTrips(t *testing.T) {
	seeded := DefaultAlphabet().Shuffled("hunter2")
	hex, _ := NewAlphabet("0123456789abcdef")
	for _, a := range []*Alphabet{DefaultAlphabet(), seeded, hex} {
		for _, kind := range []string{"X", "XY"} {
			id, err := New(7, 12345, kind, WithAlphabet(a))
			if err != nil {
				t.Fatal(err)
			}
			back, err := Parse(id.StringValue(), WithAlphabet(a))
			if err != nil || back != id {
				t.Errorf("alphabet %q: parse(%q) = %v, %v", a, id, back, err)
			}
		}
	}
}

func TestWrongAlphabetFailsOrDecodesDifferently(t *testing.T) {
	hex, _ := NewAlphabet("0123456789abcdef")
	id, _ := New(7, 12345, "O", WithAlphabet(hex))
	// a body spelled with symbols the default alphabet has too decodes, but never to the same numbers
	if back, err := Parse(id.StringValue()); err == nil && back.RawValues() == id.RawValues() {
		t.Error("a different alphabet must not decode to the same numbers")
	}
	// a body holding symbols the alphabet lacks is rejected
	def, _ := New(7, 12345, "O")
	if _, err := Parse(def.StringValue(), WithAlphabet(hex)); err == nil {
		t.Error("a body with foreign symbols must be rejected")
	}
}
