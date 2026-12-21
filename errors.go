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

	// ErrInvalidPrefixSeparator means the underscore run between the prefix and the body
	// matches neither format, or a format the separator mode in effect does not accept.
	ErrInvalidPrefixSeparator = errors.New("strictid: prefix separator does not match the separator mode")

	// ErrAlreadyBootstrapped means a different configuration is already installed.
	ErrAlreadyBootstrapped = errors.New("strictid: a different configuration is already bootstrapped")

	// ErrTooFewSymbols means an alphabet holds fewer than MinAlphabetSize symbols.
	ErrTooFewSymbols = errors.New("strictid: alphabet needs at least 3 symbols")

	// ErrDuplicateSymbols means an alphabet's symbols are not unique.
	ErrDuplicateSymbols = errors.New("strictid: alphabet symbols must be unique")

	// ErrReservedSeparatorSymbol means an alphabet contains the reserved underscore.
	ErrReservedSeparatorSymbol = errors.New("strictid: the underscore is reserved for the prefix separator")

	// ErrNonASCIISymbols means an alphabet contains a non-ASCII symbol.
	ErrNonASCIISymbols = errors.New("strictid: alphabet symbols must be ASCII")

	// ErrNonPrintableSymbols means an alphabet contains a control character or a space.
	ErrNonPrintableSymbols = errors.New("strictid: alphabet symbols must be printable and not a space")

	// ErrWrongIDPrefix means the ID's prefix does not match the expected IDOf[T] type.
	ErrWrongIDPrefix = errors.New("strictid: ID prefix does not match the expected type")
)
