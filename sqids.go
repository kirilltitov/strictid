package strictid

import (
	"fmt"
	"math"

	sqids "github.com/sqids/sqids-go"
)

// The alphabet is rawAlphabet (0-9, a-z, A-Z) sorted by ASCII code, which yields
// digits, then uppercase, then lowercase letters. The underscore is not part of the
// sqids alphabet — it is reserved for the prefix zone.
const (
	// Alphabet is the sqids alphabet (62 characters).
	Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	// FullAlphabet is Alphabet plus the reserved underscore.
	FullAlphabet = Alphabet + "_"

	// AlphabetSize is the number of characters in Alphabet.
	AlphabetSize = len(Alphabet)
	// FullAlphabetSize is the number of characters in FullAlphabet.
	FullAlphabetSize = len(FullAlphabet)

	// PrefixSize is the fixed width of the prefix zone (entityKind + '_' padding).
	PrefixSize = 3

	// MinLength is the minimum length of the encoded sqids body.
	MinLength = 6

	// MaxIdentifier is the maximum identifier (2^53 - 1, the safe integer limit).
	MaxIdentifier int64 = 9_007_199_254_740_991
)

// The single sqids encoder instance. Its parameters are deterministic and valid, so an
// initialization error would indicate a programming error — we panic.
var sqidsEncoder = mustNewSqids()

func mustNewSqids() *sqids.Sqids {
	s, err := sqids.New(sqids.Options{
		Alphabet:  Alphabet,
		MinLength: MinLength,
	})
	if err != nil {
		panic("strictid: failed to initialize sqids encoder: " + err.Error())
	}
	return s
}

// encode encodes three values into a sqids string. Negative values are not allowed
// (sqids operates on unsigned numbers) and result in ErrParse.
func encode(values [3]int64) (string, error) {
	nums := make([]uint64, len(values))
	for i, v := range values {
		if v < 0 {
			return "", fmt.Errorf("%w: negative value %d", ErrParse, v)
		}
		nums[i] = uint64(v)
	}
	return sqidsEncoder.Encode(nums)
}

// decode parses a sqids body into a slice of int64.
//
// sqids-go works with uint64 and silently wraps on overflow instead of reporting an
// error. To guard against that, this applies canonical validation: the body is decoded
// and immediately re-encoded — if the result does not match the original string, the
// input is rejected as invalid (ErrParse). This rejects any garbage, including overflows.
// Any string produced by encode is canonical by construction, so round-tripping valid
// identifiers is unaffected.
//
// The number of values is NOT checked here (the caller does that), since a valid
// canonical string may encode a number of values other than three.
func decode(body string) ([]int64, error) {
	nums := sqidsEncoder.Decode(body)

	canonical, err := sqidsEncoder.Encode(nums)
	if err != nil || canonical != body {
		return nil, ErrParse
	}

	out := make([]int64, len(nums))
	for i, n := range nums {
		// A value that does not fit into int64 is rejected as invalid.
		if n > math.MaxInt64 {
			return nil, ErrParse
		}
		out[i] = int64(n)
	}
	return out, nil
}
