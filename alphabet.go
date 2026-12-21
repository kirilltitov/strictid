package strictid

import (
	"fmt"
	"math"
	"strings"

	sqids "github.com/sqids/sqids-go"
)

const (
	// PrefixSize is the width the prefix zone (entityKind plus underscore padding) is filled
	// up to in the legacy format. It is irrelevant to the modern format, where the separator
	// is always a single underscore.
	PrefixSize = 3

	// MinLength is the minimum length of the encoded sqids body.
	MinLength = 6

	// MaxIdentifier is the maximum identifier (2^53 - 1, the safe integer limit).
	MaxIdentifier int64 = 9_007_199_254_740_991

	// MinAlphabetSize is the fewest symbols an alphabet may hold.
	MinAlphabetSize = 3

	// defaultSymbols is the built-in alphabet: digits, uppercase and lowercase Latin letters
	// in code-point order.
	defaultSymbols = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

	// AllowedSymbols is every symbol an alphabet may draw on: printable ASCII in code-point
	// order, minus the space and the reserved underscore. The 62 alphanumerics come first, so
	// its first 62 symbols are exactly the default alphabet.
	//
	// The 31 symbols that follow are punctuation. Identifiers spelled with them are NOT safe
	// to hand to a URL, a JSON string, a shell, a filename or a regex unescaped.
	AllowedSymbols = defaultSymbols + "!\"#$%&'()*+,-./:;<=>?@[\\]^`{|}~"

	// MaxAlphabetSize is the most symbols an alphabet can hold: every symbol of AllowedSymbols, once.
	MaxAlphabetSize = len(AllowedSymbols)
)

// Alphabet is the set of symbols an identifier body is spelled with, in the order that gives
// them their numeric values. Both the set and the order are configurable; the order is part
// of the format: the same numbers over the same symbols in a different order encode to a
// different string.
//
// Symbols are limited to what sqids itself can encode: printable ASCII, no space, and not the
// underscore, which is reserved for the prefix separator.
//
// An Alphabet is immutable and safe for concurrent use. Build one with NewAlphabet,
// DefaultAlphabet or Alphabet.Shuffled.
type Alphabet struct {
	symbols string
	sqids   *sqids.Sqids
}

var defaultAlphabet = mustAlphabet(defaultSymbols)

// DefaultAlphabet returns the built-in alphabet (0-9, A-Z, a-z).
func DefaultAlphabet() *Alphabet { return defaultAlphabet }

// NewAlphabet builds an alphabet from symbols in the order you want them.
//
// It returns ErrTooFewSymbols, ErrDuplicateSymbols, ErrReservedSeparatorSymbol,
// ErrNonASCIISymbols or ErrNonPrintableSymbols when the symbols cannot spell identifiers.
func NewAlphabet(symbols string) (*Alphabet, error) {
	runes := []rune(symbols)
	if len(runes) < MinAlphabetSize {
		return nil, ErrTooFewSymbols
	}
	seen := make(map[rune]struct{}, len(runes))
	for _, r := range runes {
		if _, dup := seen[r]; dup {
			return nil, ErrDuplicateSymbols
		}
		seen[r] = struct{}{}
	}
	if strings.ContainsRune(symbols, '_') {
		return nil, ErrReservedSeparatorSymbol
	}
	for _, r := range runes {
		if r > 0x7f {
			return nil, ErrNonASCIISymbols
		}
	}
	for _, r := range runes {
		if r < 0x21 || r > 0x7e {
			return nil, ErrNonPrintableSymbols
		}
	}
	return newTrustedAlphabet(symbols)
}

func newTrustedAlphabet(symbols string) (*Alphabet, error) {
	s, err := sqids.New(sqids.Options{Alphabet: symbols, MinLength: MinLength})
	if err != nil {
		return nil, fmt.Errorf("strictid: failed to initialize sqids encoder: %w", err)
	}
	return &Alphabet{symbols: symbols, sqids: s}, nil
}

func mustAlphabet(symbols string) *Alphabet {
	a, err := newTrustedAlphabet(symbols)
	if err != nil {
		panic(err)
	}
	return a
}

// String returns the symbols in order.
func (a *Alphabet) String() string { return a.symbols }

// Len returns how many symbols the alphabet holds.
func (a *Alphabet) Len() int { return len(a.symbols) }

// Equal reports whether both alphabets hold the same symbols in the same order.
func (a *Alphabet) Equal(other *Alphabet) bool {
	if a == nil || other == nil {
		return a == other
	}
	return a.symbols == other.symbols
}

// Shuffled returns the same symbols in a different order, derived from seed: the same seed
// gives the same permutation on every platform, in every run, forever, and in any other
// implementation that follows the recipe (the Swift StrictID library included).
//
// The recipe: the seed's UTF-8 bytes are folded into 64 bits with FNV-1a, SplitMix64 runs from
// there, and the symbols are permuted by a Fisher-Yates walk down from the last index, taking
// j = next() % (i + 1) at every step.
//
// This is obfuscation, not encryption: it only makes identifiers unguessable to someone who
// has not seen enough of them. Never treat a secret seed as access control. The format carries
// no checksum, so reading an identifier with a wrong alphabet may silently decode to different
// numbers.
func (a *Alphabet) Shuffled(seed string) *Alphabet {
	g := newSeededGenerator(seed)
	symbols := []byte(a.symbols)
	for i := len(symbols) - 1; i > 0; i-- {
		j := int(g.next() % uint64(i+1))
		symbols[i], symbols[j] = symbols[j], symbols[i]
	}
	return mustAlphabet(string(symbols))
}

// seededGenerator is a deterministic, portable PRNG (FNV-1a seeding, SplitMix64 stream).
// It is not cryptographic.
type seededGenerator struct{ state uint64 }

func newSeededGenerator(seed string) *seededGenerator {
	hash := uint64(0xcbf29ce484222325) // FNV-1a 64-bit offset basis
	for i := 0; i < len(seed); i++ {
		hash ^= uint64(seed[i])
		hash *= 0x100000001b3 // FNV-1a 64-bit prime
	}
	return &seededGenerator{state: hash}
}

func (g *seededGenerator) next() uint64 {
	g.state += 0x9e3779b97f4a7c15
	z := g.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// encode encodes three values into a sqids string. Negative values are not allowed
// (sqids operates on unsigned numbers) and result in ErrParse.
func (a *Alphabet) encode(values [3]int64) (string, error) {
	nums := make([]uint64, len(values))
	for i, v := range values {
		if v < 0 {
			return "", fmt.Errorf("%w: negative value %d", ErrParse, v)
		}
		nums[i] = uint64(v)
	}
	return a.sqids.Encode(nums)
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
func (a *Alphabet) decode(body string) ([]int64, error) {
	nums := a.sqids.Decode(body)

	canonical, err := a.sqids.Encode(nums)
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
