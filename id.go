package strictid

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ID is a strict string identifier of the form {PREFIX}_{sqids}.
//
// All fields are unexported and comparable (string, [3]int64, string), so an ID can
// be compared with == and used as a map key without any extra work. The zero ID is
// invalid — create IDs only via New, NewFromRawValues, Parse or NewExternalUUID*.
type ID struct {
	entityKind  string
	rawValues   [3]int64 // [shardNumber, bytesSum(entityKind), identifier]
	stringValue string
}

// New creates an ID from a shard number and an identifier, automatically computing
// the middle element of rawValues as the sum of the UTF-8 bytes of entityKind.
func New(shardNumber, identifier int64, entityKind string) (ID, error) {
	return NewFromRawValues([3]int64{shardNumber, bytesSum(entityKind), identifier}, entityKind)
}

// NewFromRawValues creates an ID from explicit rawValues. The caller is responsible
// for computing the middle element (bytesSum); New is usually preferable.
func NewFromRawValues(rawValues [3]int64, entityKind string) (ID, error) {
	if n := utf8.RuneCountInString(entityKind); n < 1 || n > 2 {
		return ID{}, ErrInvalidEntityPrefixLength
	}
	if rawValues[2] > MaxIdentifier {
		return ID{}, ErrTooBigIdentifier
	}

	encoded, err := encode(rawValues)
	if err != nil {
		return ID{}, fmt.Errorf("%w: %v", ErrParse, err)
	}

	stringValue := entityKind + paddingFor(entityKind) + encoded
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

// paddingFor returns the underscore padding that fills the prefix zone up to PrefixSize.
func paddingFor(entityKind string) string {
	return strings.Repeat("_", PrefixSize-utf8.RuneCountInString(entityKind))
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

// Parse parses a string representation back into an ID.
func Parse(input string) (ID, error) {
	// External UUID: the prefix starts with the reserved underscore marker. Regular
	// identifiers never start with '_', so this branch is strictly additive.
	if len(input) > 0 && input[0] == '_' {
		return parseExternal(input)
	}

	// Prefix zone: the leading non-'_' characters form the entityKind; the body starts
	// at the first non-'_' character immediately following an underscore. Neither the
	// entityKind nor the sqids body contains underscores, so the scan is unambiguous. If
	// there is no transition (the input has no '_'), the body is the whole string.
	var entityKind strings.Builder
	bodyStart := 0
	var prev byte // 0 != '_' is a correct start: the first non-'_' char goes into entityKind
	for i := 0; i < len(input); i++ {
		c := input[i]
		if c != '_' {
			if prev == '_' {
				bodyStart = i
				break
			}
			entityKind.WriteByte(c)
		}
		prev = c
	}

	body := input[bodyStart:]
	rawValues, err := decode(body)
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
