package strictid

import (
	"errors"
	"strings"
	"testing"
)

func TestNegativeRawValueRejected(t *testing.T) {
	if _, err := NewFromRawValues([3]int64{-1, 0, 0}, "P"); !errors.Is(err, ErrParse) {
		t.Errorf("err = %v, want ErrParse for negative value", err)
	}
}

func TestParseTooBigIdentifier(t *testing.T) {
	// A body encoding identifier > MaxIdentifier (but within int64) must be rejected.
	body, err := defaultAlphabet.sqids.Encode([]uint64{0, 0, uint64(MaxIdentifier) + 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse("P__" + body); !errors.Is(err, ErrTooBigIdentifier) {
		t.Errorf("err = %v, want ErrTooBigIdentifier", err)
	}
}

func TestParseExternalTooShort(t *testing.T) {
	if _, err := Parse("_U"); !errors.Is(err, ErrInvalidInputStringSize) {
		t.Errorf("err = %v, want ErrInvalidInputStringSize", err)
	}
}

func TestParseExternalEmptyKind(t *testing.T) {
	// A prefix zone of only underscores → empty entityKind → ErrInvalidEntityPrefixLength.
	body, err := defaultAlphabet.sqids.Encode([]uint64{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse("___" + body); !errors.Is(err, ErrInvalidEntityPrefixLength) {
		t.Errorf("err = %v, want ErrInvalidEntityPrefixLength", err)
	}
}

func TestParseExternalWrongCount(t *testing.T) {
	body, err := defaultAlphabet.sqids.Encode([]uint64{1, 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse("_U_" + body); !errors.Is(err, ErrInvalidInputRawValuesSize) {
		t.Errorf("err = %v, want ErrInvalidInputRawValuesSize", err)
	}
}

func TestParseNoUnderscore(t *testing.T) {
	// A string with no underscores: body = whole string, entityKind = whole string (too long).
	body, err := defaultAlphabet.sqids.Encode([]uint64{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsRune(body, '_') {
		t.Skip("encoded body unexpectedly contains underscore")
	}
	if _, err := Parse(body); !errors.Is(err, ErrInvalidEntityPrefixLength) {
		t.Errorf("err = %v, want ErrInvalidEntityPrefixLength", err)
	}
}

func TestParseEmptyString(t *testing.T) {
	if _, err := Parse(""); !errors.Is(err, ErrInvalidInputRawValuesSize) {
		t.Errorf("err = %v, want ErrInvalidInputRawValuesSize", err)
	}
}

func TestUnwrapParseError(t *testing.T) {
	// The wrapped cause must remain available via errors.Unwrap.
	_, err := NewFromRawValues([3]int64{-5, 0, 0}, "P")
	if err == nil || !errors.Is(err, ErrParse) {
		t.Fatalf("err = %v, want wrapped ErrParse", err)
	}
	if errors.Unwrap(err) == nil {
		t.Error("expected an unwrappable cause under ErrParse")
	}
}
