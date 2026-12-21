// Package strictid implements strict string identifiers of the form
// {PREFIX}_{sqids} (for example, P_zuYa75Z5).
//
// The internal representation is three int64 values:
// [shardNumber, bytesSum(entityKind), identifier], encoded via sqids. The middle
// element (the sum of the UTF-8 bytes of entityKind) makes encoded strings of
// different entity types look visually distinct even when shardNumber and
// identifier are identical.
//
// Encoding uses the canonical sqids algorithm (github.com/sqids/sqids-go) with a
// minimum body length of MinLength. The alphabet (Alphabet, optionally permuted by a
// secret seed) and the separator between the prefix and the body (SeparatorMode, so
// that legacy "P__zuYa75Z5" identifiers stay readable and writable) are chosen once at
// startup with Bootstrap, and can be overridden per call with WithAlphabet and
// WithSeparatorMode.
//
// Beyond "internal" identifiers, the package can wrap external UUIDs of any version
// losslessly (see NewExternalUUID and ID.ExternalUUID), and provides the type-safe
// wrapper IDOf[T], which prevents mixing identifiers of different entity types at
// compile time.
package strictid
