package strictid

import "errors"

// Library errors. Compare them with errors.Is. sqids parsing failures are wrapped in
// ErrParse (errors.Is(err, ErrParse) == true), with the original cause available via
// errors.Unwrap.
var (
	// ErrParse is a sqids body parsing error (invalid string, overflow, non-canonical form).
	ErrParse = errors.New("strictid: sqids parsing error")

	// ErrInvalidInputStringSize means the input string is too short.
	ErrInvalidInputStringSize = errors.New("strictid: input string has an invalid length")

	// ErrInvalidInputRawValuesSize means the decoded value count is not exactly three.
	ErrInvalidInputRawValuesSize = errors.New("strictid: decoded raw values must be a 3-element tuple")

	// ErrTooBigIdentifier means the identifier exceeds MaxIdentifier.
	ErrTooBigIdentifier = errors.New("strictid: identifier must be <= MaxIdentifier")

	// ErrInvalidEntityPrefixLength means the entityKind is not 1 or 2 characters long.
	ErrInvalidEntityPrefixLength = errors.New("strictid: entity prefix must be 1 or 2 characters long")

	// ErrInvalidExternalEntityKind means the external entityKind is not of the form "_X"
	// (the marker '_' followed by exactly one non-'_' character).
	ErrInvalidExternalEntityKind = errors.New("strictid: external entity kind must be the marker '_' followed by exactly one non-'_' character")

	// ErrWrongIDPrefix means the ID's prefix does not match the expected IDOf[T] type.
	ErrWrongIDPrefix = errors.New("strictid: ID prefix does not match the expected type")
)
