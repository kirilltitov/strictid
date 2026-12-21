package strictid

// IDPrefixable must be implemented by any type used as the IDOf[T] parameter.
//
// The contract is a single method returning the entity's prefix string. IDPrefix is
// called on the zero value of T, so the implementation must be stateless and use a
// value receiver (not a pointer):
//
//	type Page struct{}
//	func (Page) IDPrefix() string { return "P" }
//
//	idOf, err := strictid.ParseIDOf[Page]("P_zuYa75Z5")
type IDPrefixable interface {
	IDPrefix() string
}

// IDOf is a typed wrapper over ID that prevents mixing identifiers of different entity
// types. IDOf[Page] and IDOf[User] are distinct, mutually incompatible types at compile time.
//
// IDOf[T] is comparable with == and usable as a map key (it holds only a comparable ID).
type IDOf[T IDPrefixable] struct {
	base ID
}

// NewIDOf wraps an ID, checking that its prefix matches T.IDPrefix().
//
// Go methods cannot take their own type parameters, so wrapping is provided as a free
// generic function rather than a method on ID.
func NewIDOf[T IDPrefixable](base ID) (IDOf[T], error) {
	var prototype T
	if prototype.IDPrefix() != base.entityKind {
		return IDOf[T]{}, ErrWrongIDPrefix
	}
	return IDOf[T]{base: base}, nil
}

// ParseIDOf parses a string into an ID and wraps it in IDOf[T].
func ParseIDOf[T IDPrefixable](input string, opts ...Option) (IDOf[T], error) {
	base, err := Parse(input, opts...)
	if err != nil {
		return IDOf[T]{}, err
	}
	return NewIDOf[T](base)
}

// Equal reports whether both IDs are the same identifier, whatever their spelling.
func (id IDOf[T]) Equal(other IDOf[T]) bool { return id.base.Equal(other.base) }

// Base returns the wrapped ID.
func (id IDOf[T]) Base() ID { return id.base }

// StringValue returns the string representation (delegates to the base ID).
func (id IDOf[T]) StringValue() string { return id.base.stringValue }

// String implements fmt.Stringer (delegates to the base ID).
func (id IDOf[T]) String() string { return id.base.String() }

// MarshalText implements encoding.TextMarshaler (delegates to the base ID).
func (id IDOf[T]) MarshalText() ([]byte, error) {
	return id.base.MarshalText()
}

// UnmarshalText implements encoding.TextUnmarshaler: parses the string and checks the type prefix.
func (id *IDOf[T]) UnmarshalText(text []byte) error {
	var base ID
	if err := base.UnmarshalText(text); err != nil {
		return err
	}
	wrapped, err := NewIDOf[T](base)
	if err != nil {
		return err
	}
	*id = wrapped
	return nil
}
