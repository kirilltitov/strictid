# strictid

Strict string identifiers of the form `{PREFIX}_{sqids}` (for example, `P_zuYa75Z5`).
A Go port of the Swift library [StrictID](https://github.com/kirilltitov/swift-strict-id).

The internal representation is three `int64` values: `[shardNumber, bytesSum(entityKind),
identifier]`, encoded via [sqids](https://sqids.org). The middle element (the sum of the
UTF-8 bytes of the entity prefix) makes strings of different entity types look visually
distinct even when `shardNumber` and `identifier` are identical.

Encoding uses the canonical sqids algorithm ([sqids-go](https://github.com/sqids/sqids-go))
with a configurable alphabet and a minimum body length of 6. The exact output is pinned by
golden vectors with hardcoded expected strings (`golden_test.go`), shared with the Swift library.

Version 0.1.0 brings the library to parity with Swift StrictID 0.1.0: a single underscore
after the prefix by default, a compatibility mode for the legacy double underscore, and
configurable alphabets. **If you upgrade from 0.0.1 and already have identifiers in the
legacy format, install `Legacy` mode at startup** (see below), otherwise new identifiers are
spelled `P_...` instead of `P__...`.

## Installation

```sh
go get github.com/kirilltitov/strictid
```

## Usage

```go
import "github.com/kirilltitov/strictid"

// Construction
id, err := strictid.New(1337, 42, "P")   // P_zuYa75Z5
_ = id.ShardNumber()                       // 1337
_ = id.Identifier()                        // 42
_ = id.EntityKind()                        // "P"

// Parsing
id, err = strictid.Parse("P_zuYa75Z5")   // the legacy "P__zuYa75Z5" parses too
```

### Separator formats and compatibility

The format used to pad the prefix zone with underscores to `PrefixSize` (3) characters, so a
one-character prefix was followed by **two** of them: `P__zuYa75Z5`. Identifiers are
variable-length, so the padding buys nothing and the current format separates the prefix
from the body with exactly one underscore: `P_zuYa75Z5`. Only one-character prefixes are
affected: a two-character prefix (`PL_...`) and an external-UUID prefix (`_U_...`) are
byte-identical in both formats.

`SeparatorMode` decides which format is rendered and which ones `Parse` accepts:

| Mode                      | Renders       | Accepts     |
|---------------------------|---------------|-------------|
| `StrictModern`            | `P_zuYa75Z5`  | modern only |
| `Modern` (zero, default)  | `P_zuYa75Z5`  | both        |
| `Legacy`                  | `P__zuYa75Z5` | both        |
| `StrictLegacy`            | `P__zuYa75Z5` | legacy only |

Anything that matches neither format (three underscores in a row, say) is rejected in every
mode with `ErrInvalidPrefixSeparator`, as is a format a strict mode does not accept. The four
modes form a ladder for rolling a fleet over without a flag day: `StrictLegacy` → `Legacy` →
`Modern` → `StrictModern`.

```go
// once, at startup, before the first identifier is created or parsed
if err := strictid.Bootstrap(strictid.Configuration{SeparatorMode: strictid.Legacy}); err != nil {
    log.Fatal(err)
}

// per-call override wherever one process deals with both formats at once
id, _ := strictid.New(7, 12345, "O", strictid.WithSeparatorMode(strictid.Modern))
parsed, _ := strictid.Parse(incoming, strictid.WithSeparatorMode(strictid.StrictLegacy))
```

`Parse` never rewrites what it was handed: `StringValue` keeps the exact input, so an identifier
read in the legacy format is written back in the legacy format (text and JSON included).
Because `ID` is a comparable struct, `==` compares the spelling too; to compare identity, use
`a.Equal(b)` or `a.Key()` as a map key. To rewrite a legacy identifier in the modern format,
re-render it from its parts:

```go
modern, err := strictid.NewFromRawValues(legacy.RawValues(), legacy.EntityKind(), strictid.WithSeparatorMode(strictid.Modern))
```

### Alphabets and bootstrap

`Alphabet` lets a deployment choose both the set of symbols (3 to 93 printable ASCII symbols,
never a space or the reserved `_`) and their order:

```go
hex, err := strictid.NewAlphabet("0123456789abcdef")
id, _ := strictid.New(7, 12345, "O", strictid.WithAlphabet(hex)) // O_bd747ae812
```

An alphabet permuted by a secret seed keeps its symbols but changes what they mean, so
identifiers stop being readable by anybody running stock sqids. The permutation is stable
forever and identical to Swift StrictID's (FNV-1a seeding, SplitMix64, Fisher-Yates):

```go
secret := os.Getenv("STRICT_ID_SEED")
if secret == "" {
    log.Fatal("STRICT_ID_SEED is not set") // do not silently fall back to the standard order
}
err := strictid.Bootstrap(strictid.Configuration{}.WithSeed(secret))
```

> **This is obfuscation, not encryption**, and the format carries no checksum: reading an
> identifier with a wrong alphabet may silently decode to different numbers. Rotating a seed
> rewrites every identifier you have ever issued. Only the default 62 alphanumerics travel
> everywhere unescaped; see the Swift README for the warning about wider alphabets.

`Bootstrap` installs the configuration (alphabet and separator mode) for the process.
Bootstrapping the same configuration again does nothing; a different one returns
`ErrAlreadyBootstrapped` (use `BootstrapReplacing` to replace it deliberately).
`InstalledConfiguration()` reads it back. Every function that creates or parses identifiers
falls back to it one dimension at a time, so `WithAlphabet` / `WithSeparatorMode` override only
their own dimension.

### Type-safe identifiers — `IDOf[T]`

```go
type Page struct{}
func (Page) IDPrefix() string { return "P" }

type User struct{}
func (User) IDPrefix() string { return "U" }

pageID, err := strictid.ParseIDOf[Page]("P_zuYa75Z5") // ok
_, err = strictid.ParseIDOf[Page]("U__...")            // ErrWrongIDPrefix

// IDOf[Page] and IDOf[User] are distinct, mutually incompatible types at compile time.
```

`IDPrefixable` is implemented by a stateless type with a value receiver: `IDPrefix()` is
called on the zero value of `T`.

### External UUIDs

A UUID of any version is wrapped into an identifier losslessly (layout `shard(53) + slot(22)
+ identifier(53) = 128 bits`):

```go
import "github.com/google/uuid"

id, _ := strictid.NewExternalUUID(uuid.New())   // _U_...
u, ok := id.ExternalUUID()                        // (uuid.UUID, true)

id2, _ := strictid.New(1, 2, "P")
_, ok = id2.ExternalUUID()                        // (zero, false) — a regular internal ID
```

### JSON

`ID` and `IDOf[T]` implement `encoding.TextMarshaler`/`TextUnmarshaler`, so they are encoded
in JSON as strings and are usable as JSON map keys.

## Port decisions (Swift → Go)

This package is a Go port of the Swift [StrictID](https://github.com/kirilltitov/swift-strict-id)
library. The main adaptations:

| Swift | Go |
|---|---|
| `sqids-swift` (Int64, throws on overflow) | `sqids-go` (uint64). Canonical re-validation in `Parse` replaces the missing overflow throw and rejects any non-canonical input |
| `rawValues: [Int64]` | `[3]int64` (an array makes `ID` comparable and usable as a map key without wrappers) |
| `throws(E)` + error enum | sentinel errors (`errors.Is`); the sqids cause is wrapped in `ErrParse` (`errors.Unwrap`) |
| `IDPrefixable` with `associatedtype IDPrefixEnum` | generics + the `IDPrefixable { IDPrefix() string }` interface; the associated-type/enum machinery is dropped (no Go equivalent) |
| `id.of(T.self)` | `strictid.NewIDOf[T](id)` (Go methods cannot take type parameters) |
| `ID.bootstrap`, `ID.SeparatorMode`, `ID.Alphabet`, `mode:`/`alphabet:` arguments | `Bootstrap`, `SeparatorMode`, `Alphabet`, `WithSeparatorMode`/`WithAlphabet` options |
| `ID: Equatable` by identity (spelling ignored) | `==` compares the spelling too; `Equal` / `Key` compare identity |
| `Codable` (single value) | `encoding.TextMarshaler`/`TextUnmarshaler` |
| `Foundation.UUID` | `github.com/google/uuid` |
| `CustomReflectable`/`Mirror` | dropped (no equivalent) |

## Tests

```sh
go test ./...
go test -race -cover ./...
```

## License

[MIT](LICENSE)
