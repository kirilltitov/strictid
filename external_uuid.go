package strictid

import (
	"strings"

	"github.com/google/uuid"
)

// External UUID compatibility.
//
// An external UUID (of any version) fits into the triple of numbers losslessly: under
// the real constraints (fields >= 0, identifier <= 2^53-1) the 3xint64 container yields
// 53+53+22 = 128 usable bits, exactly as many as a UUID has. The layout is fixed:
// shard(53) + bytesSum-slot(22) + identifier(53). The UUID version/variant bits are not
// singled out — they ride along inside those 128 bits.
//
// The marker that says "this ID holds an external UUID" is the reserved '_' as the first
// character of the prefix (an entityKind like "_X"). The underscore is outside the regular
// prefix alphabet, so the branch is additive.

// DefaultExternalEntityKind is the default prefix for a wrapped external UUID: marker '_' + 'U'.
const DefaultExternalEntityKind = "_U"

// NewExternalUUID wraps an external UUID losslessly using DefaultExternalEntityKind.
//
// There is no separator mode to speak of here: an external prefix is two characters long, so
// both formats render it with a single underscore. Only WithAlphabet matters.
func NewExternalUUID(u uuid.UUID, opts ...Option) (ID, error) {
	return NewExternalUUIDWithKind(u, DefaultExternalEntityKind, opts...)
}

// NewExternalUUIDWithKind wraps an external UUID using the given external prefix.
//
// entityKind must be the marker '_' followed by exactly one non-'_' character (for
// example, "_U" or "_X").
func NewExternalUUIDWithKind(u uuid.UUID, entityKind string, opts ...Option) (ID, error) {
	r := []rune(entityKind)
	if len(r) != 2 || r[0] != '_' || r[1] == '_' {
		return ID{}, ErrInvalidExternalEntityKind
	}
	return NewFromRawValues(pack(u), entityKind, opts...)
}

// parseExternal parses an external ID. The prefix zone always occupies exactly PrefixSize
// characters (entityKind + '_' padding) in both formats, so the body starts at offset
// PrefixSize whatever the separator mode.
func parseExternal(input string, alphabet *Alphabet) (ID, error) {
	runes := []rune(input)
	if len(runes) < PrefixSize {
		return ID{}, ErrInvalidInputStringSize
	}

	// entityKind = the prefix zone without TRAILING underscores (the leading marker is kept).
	entityKind := strings.TrimRight(string(runes[:PrefixSize]), "_")

	body := string(runes[PrefixSize:])
	rawValues, err := alphabet.decode(body)
	if err != nil {
		return ID{}, err
	}
	if len(rawValues) != 3 {
		return ID{}, ErrInvalidInputRawValuesSize
	}

	var rv [3]int64
	copy(rv[:], rawValues)
	return newWithStringValue(rv, entityKind, input)
}

// ExternalUUID returns the reconstructed external UUID and true if this ID wraps a UUID
// (the prefix starts with '_'). For a regular internal identifier it returns (zero, false).
func (id ID) ExternalUUID() (uuid.UUID, bool) {
	if !strings.HasPrefix(id.entityKind, "_") {
		return uuid.UUID{}, false
	}
	return unpack(id.rawValues), true
}

const (
	mask53 uint64 = (1 << 53) - 1
	mask42 uint64 = (1 << 42) - 1
	mask22 uint64 = (1 << 22) - 1
	mask11 uint64 = (1 << 11) - 1
)

// pack packs a 128-bit UUID into [shard(53), bytesSum-slot(22), identifier(53)].
// uuid.UUID is a [16]byte in big-endian order (b[0] is the most significant byte).
func pack(u uuid.UUID) [3]int64 {
	var hi, lo uint64
	for i := 0; i < 8; i++ {
		hi = (hi << 8) | uint64(u[i])
	}
	for i := 8; i < 16; i++ {
		lo = (lo << 8) | uint64(u[i])
	}

	identifier := lo & mask53                   // bits 0..52
	shard := (lo >> 53) | ((hi & mask42) << 11) // bits 53..105
	slot := (hi >> 42) & mask22                 // bits 106..127

	return [3]int64{int64(shard), int64(slot), int64(identifier)}
}

// unpack is the exact inverse of pack.
func unpack(rawValues [3]int64) uuid.UUID {
	shard := uint64(rawValues[0])
	slot := uint64(rawValues[1])
	identifier := uint64(rawValues[2])

	lo := (identifier & mask53) | ((shard & mask11) << 53)
	hi := ((shard & mask53) >> 11) | ((slot & mask22) << 42)

	var u uuid.UUID
	for i := 0; i < 8; i++ {
		u[7-i] = byte((hi >> (8 * uint64(i))) & 0xFF)
	}
	for i := 0; i < 8; i++ {
		u[15-i] = byte((lo >> (8 * uint64(i))) & 0xFF)
	}
	return u
}
