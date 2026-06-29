# strictid

Strict string identifiers of the form `{PREFIX}_{sqids}` (for example, `P__zuYa75Z5`).
A Go port of the Swift library [StrictID](https://github.com/kirilltitov/swift-strict-id).

The internal representation is three `int64` values: `[shardNumber, bytesSum(entityKind),
identifier]`, encoded via [sqids](https://sqids.org). The middle element (the sum of the
UTF-8 bytes of the entity prefix) makes strings of different entity types look visually
distinct even when `shardNumber` and `identifier` are identical.

Encoding uses the canonical sqids algorithm ([sqids-go](https://github.com/sqids/sqids-go))
with a fixed alphabet and minimum length. The exact output is pinned by golden vectors with
hardcoded expected strings (`golden_test.go`).

## Installation

```sh
go get github.com/kirilltitov/strictid
```

## Usage

```go
import "github.com/kirilltitov/strictid"

// Construction
id, err := strictid.New(1337, 42, "P")   // P__zuYa75Z5
_ = id.ShardNumber()                       // 1337
_ = id.Identifier()                        // 42
_ = id.EntityKind()                        // "P"

// Parsing
id, err = strictid.Parse("P__zuYa75Z5")
```

### Type-safe identifiers — `IDOf[T]`

```go
type Page struct{}
func (Page) IDPrefix() string { return "P" }

type User struct{}
func (User) IDPrefix() string { return "U" }

pageID, err := strictid.ParseIDOf[Page]("P__zuYa75Z5") // ok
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
