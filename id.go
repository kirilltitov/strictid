package strictid

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ID is a strict string identifier of the form {PREFIX}_{sqids} (for example, "P_zuYa75Z5").
//
// The prefix and the body are separated by a single underscore. Identifiers created before
// the format change pad the prefix zone to PrefixSize characters instead ("P__zuYa75Z5");
// SeparatorMode selects which of the two forms is rendered and which ones Parse accepts.
//
// All fields are unexported and comparable (string, [3]int64, string), so an ID can
// be compared with == and used as a map key without any extra work. Note that == compares
// the spelling too: Parse keeps the exact input, so the legacy and the modern spelling of
// one identifier are different under == . Use Equal (or Key as a map key) when both
// spellings may be in circulation. The zero ID is invalid — create IDs only via New,
// NewFromRawValues, Parse or NewExternalUUID*.
type ID struct {
	entityKind  string
	rawValues   [3]int64 // [shardNumber, bytesSum(entityKind), identifier]
	stringValue string
}

// New creates an ID from a shard number and an identifier, automatically computing
// the middle element of rawValues as the sum of the UTF-8 bytes of entityKind.
//
// Options override the installed configuration (see Bootstrap) for this call only.
func New(shardNumber, identifier int64, entityKind string, opts ...Option) (ID, error) {
	return NewFromRawValues([3]int64{shardNumber, bytesSum(entityKind), identifier}, entityKind, opts...)
}

// NewFromRawValues creates an ID from explicit rawValues. The caller is responsible
// for computing the middle element (bytesSum); New is usually preferable.
func NewFromRawValues(rawValues [3]int64, entityKind string, opts ...Option) (ID, error) {
	if n := utf8.RuneCountInString(entityKind); n < 1 || n > 2 {
		return ID{}, ErrInvalidEntityPrefixLength
	}
	if rawValues[2] > MaxIdentifier {
		return ID{}, ErrTooBigIdentifier
	}

	cfg := resolve(opts)
	encoded, err := cfg.Alphabet.encode(rawValues)
	if err != nil {
		return ID{}, fmt.Errorf("%w: %v", ErrParse, err)
	}

	stringValue := entityKind + separatorFor(entityKind, cfg.SeparatorMode) + encoded
	return ID{entityKind: entityKind, rawValues: rawValues, stringValue: stringValue}, nil
}

// newWithStringValue is an internal constructor that skips re-encoding, for trusted
// calls from Parse where stringValue is already known. It repeats the same validations.
func newWithStringValue(rawValues [3]int64, entityKind, stringValue string) (ID, error) {
	if n := utf8.RuneCountInString(entityKind); n < 1 || n > 2 {
		return ID{}, ErrInvalidEntityPrefixLength
	}
	if rawValues[2] > MaxIdentifier {
		return ID{}, ErrTooBigIdentifier
	}
	return ID{entityKind: entityKind, rawValues: rawValues, stringValue: stringValue}, nil
}

// separatorFor returns the underscore run that goes between the prefix and the body: a
// single underscore in the modern format; in the legacy one, as many as it takes to fill the
// prefix zone up to PrefixSize — two for a one-character prefix, one for a two-character one,
// which is exactly why two-character prefixes render identically in both formats.
//
// It is only called after the length of entityKind has been validated to be 1 or 2.
func separatorFor(entityKind string, mode SeparatorMode) string {
	if mode.RendersLegacyPadding() {
		return strings.Repeat("_", PrefixSize-utf8.RuneCountInString(entityKind))
	}
	return "_"
}

// validateSeparator checks a parsed separator against the mode: exactly one underscore is
// the modern form, exactly PrefixSize minus the prefix length of them the legacy one. Anything
// else (three or more underscores, say) belongs to neither format and is always rejected.
func validateSeparator(length int, entityKind string, mode SeparatorMode) error {
	if length == 1 && mode.AcceptsModern() {
		return nil
	}
	if length == PrefixSize-utf8.RuneCountInString(entityKind) && mode.AcceptsLegacy() {
		return nil
	}
	return ErrInvalidPrefixSeparator
}

// EntityKind returns the entity type prefix.
func (id ID) EntityKind() string { return id.entityKind }

// StringValue returns the canonical string representation of the identifier.
func (id ID) StringValue() string { return id.stringValue }

// ShardNumber returns the first element of rawValues.
func (id ID) ShardNumber() int64 { return id.rawValues[0] }

// Identifier returns the third element of rawValues.
func (id ID) Identifier() int64 { return id.rawValues[2] }

// RawValues returns a copy of the triple [shardNumber, bytesSum, identifier].
func (id ID) RawValues() [3]int64 { return id.rawValues }

// String implements fmt.Stringer.
func (id ID) String() string { return id.stringValue }

// Equal reports whether both IDs are the same identifier: the same entity kind and the same
// rawValues, whatever their spelling ("P__zuYa75Z5" equals "P_zuYa75Z5").
func (id ID) Equal(other ID) bool {
	return id.entityKind == other.entityKind && id.rawValues == other.rawValues
}

// IdentityKey is the comparable identity of an ID: what it is, not how it is spelled.
type IdentityKey struct {
	EntityKind string
	RawValues  [3]int64
}

// Key returns the spelling-independent identity of the ID, usable as a map key when both the
// legacy and the modern format of an identifier may be in circulation.
func (id ID) Key() IdentityKey { return IdentityKey{id.entityKind, id.rawValues} }

// Parse parses a string representation back into an ID.
//
// Parse never rewrites what it was handed: StringValue keeps the exact input, so an
// identifier read in the legacy format is written back out in the legacy format. To
// re-spell it, build a new ID from its parts with NewFromRawValues.
//
// Options override the installed configuration (see Bootstrap) for this call only.
func Parse(input string, opts ...Option) (ID, error) {
	cfg := resolve(opts)

	// External UUID: the prefix starts with the reserved underscore marker. Regular
	// identifiers never start with '_', so this branch is strictly additive.
	if len(input) > 0 && input[0] == '_' {
		return parseExternal(input, cfg.Alphabet)
	}

	// Prefix zone: the leading non-'_' characters form the entityKind, followed by a run of
	// underscores; the body starts at the first non-'_' character after them. Neither the
	// entityKind nor the sqids body contains underscores, so the scan is unambiguous — the
	// separator length is what tells the two formats apart. If there is no transition (the
	// input has no '_'), the body is the whole string.
	var entityKind strings.Builder
	bodyStart := 0
	separatorLength := 0
	for i := 0; i < len(input); i++ {
		c := input[i]
		if c == '_' {
			separatorLength++
		} else if separatorLength > 0 {
			bodyStart = i
			break
		} else {
			entityKind.WriteByte(c)
		}
	}

	if separatorLength > 0 {
		if err := validateSeparator(separatorLength, entityKind.String(), cfg.SeparatorMode); err != nil {
			return ID{}, err
		}
	}

	body := input[bodyStart:]
	rawValues, err := cfg.Alphabet.decode(body)
	if err != nil {
		return ID{}, err
	}
	if len(rawValues) != 3 {
		return ID{}, ErrInvalidInputRawValuesSize
	}

	var rv [3]int64
	copy(rv[:], rawValues)
	return newWithStringValue(rv, entityKind.String(), input)
}

// bytesSum is the sum of the UTF-8 bytes of a string. Used for the middle element of rawValues.
func bytesSum(s string) int64 {
	var sum int64
	for i := 0; i < len(s); i++ {
		sum += int64(s[i])
	}
	return sum
}

// MarshalText implements encoding.TextMarshaler. As a result, an ID is encoded in JSON
// as a string (encoding/json quotes the result) and is usable in textual contexts and
// as a JSON map key.
func (id ID) MarshalText() ([]byte, error) {
	return []byte(id.stringValue), nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (id *ID) UnmarshalText(text []byte) error {
	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}
	*id = parsed
	return nil
}
