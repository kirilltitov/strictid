package strictid

import (
	"encoding/json"
	"errors"
	"testing"
)

// Helper types with different prefixes.

type Alpha struct{}

func (Alpha) IDPrefix() string { return "A" }

type Beta struct{}

func (Beta) IDPrefix() string { return "B" }

type TwoChar struct{}

func (TwoChar) IDPrefix() string { return "TC" }

// Domain stubs.

type Page struct{}

func (Page) IDPrefix() string { return "P" }

type User struct{}

func (User) IDPrefix() string { return "U" }

func mustID(t *testing.T, kind string, shard, identifier int64) ID {
	t.Helper()
	id, err := New(shard, identifier, kind)
	if err != nil {
		t.Fatalf("New(%d,%d,%q): %v", shard, identifier, kind, err)
	}
	return id
}

// Construction

func TestIDOfValidPrefix(t *testing.T) {
	base := mustID(t, "A", 1, 1)
	idOf, err := NewIDOf[Alpha](base)
	if err != nil {
		t.Fatal(err)
	}
	if idOf.Base() != base {
		t.Error("Base() mismatch")
	}
}

func TestIDOfWrongPrefix(t *testing.T) {
	base := mustID(t, "B", 1, 1)
	if _, err := NewIDOf[Alpha](base); !errors.Is(err, ErrWrongIDPrefix) {
		t.Errorf("err = %v, want ErrWrongIDPrefix", err)
	}
}

func TestIDOfTwoCharPrefix(t *testing.T) {
	base := mustID(t, "TC", 1, 1)
	if _, err := NewIDOf[TwoChar](base); err != nil {
		t.Errorf("unexpected err: %v", err)
	}
	wrong := mustID(t, "A", 1, 1)
	if _, err := NewIDOf[TwoChar](wrong); !errors.Is(err, ErrWrongIDPrefix) {
		t.Errorf("err = %v, want ErrWrongIDPrefix", err)
	}
}

// ParseIDOf

func TestParseIDOfValid(t *testing.T) {
	base := mustID(t, "A", 1337, 42)
	idOf, err := ParseIDOf[Alpha](base.StringValue())
	if err != nil {
		t.Fatal(err)
	}
	if idOf.StringValue() != base.StringValue() {
		t.Errorf("StringValue = %q, want %q", idOf.StringValue(), base.StringValue())
	}
}

func TestParseIDOfInvalidInput(t *testing.T) {
	if _, err := ParseIDOf[Alpha]("A__!!!"); !errors.Is(err, ErrParse) {
		t.Errorf("err = %v, want ErrParse", err)
	}
}

func TestParseIDOfWrongPrefix(t *testing.T) {
	base := mustID(t, "B", 0, 1)
	if _, err := ParseIDOf[Alpha](base.StringValue()); !errors.Is(err, ErrWrongIDPrefix) {
		t.Errorf("err = %v, want ErrWrongIDPrefix", err)
	}
}

// Equality and map-key usage

func TestIDOfEquality(t *testing.T) {
	a, _ := NewIDOf[Alpha](mustID(t, "A", 1, 2))
	b, _ := NewIDOf[Alpha](mustID(t, "A", 1, 2))
	if a != b {
		t.Error("equal IDOf should be ==")
	}
	c, _ := NewIDOf[Alpha](mustID(t, "A", 1, 3))
	if a == c {
		t.Error("different identifiers should differ")
	}
}

func TestIDOfUsableAsMapKey(t *testing.T) {
	id, _ := NewIDOf[Alpha](mustID(t, "A", 0, 42))
	m := map[IDOf[Alpha]]string{id: "value"}
	if m[id] != "value" {
		t.Error("IDOf must be usable as map key")
	}
}

// String / JSON

func TestIDOfStringDelegates(t *testing.T) {
	base := mustID(t, "A", 1337, 99)
	idOf, _ := NewIDOf[Alpha](base)
	if idOf.String() != base.String() {
		t.Errorf("String() = %q, want %q", idOf.String(), base.String())
	}
}

func TestIDOfJSONRoundTrip(t *testing.T) {
	base := mustID(t, "A", 42, 1000)
	original, _ := NewIDOf[Alpha](base)
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded IDOf[Alpha]
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded != original {
		t.Errorf("json round-trip: %+v vs %+v", decoded, original)
	}
}

func TestIDOfJSONEncodesIdenticalToBase(t *testing.T) {
	base := mustID(t, "A", 0, 1)
	idOf, _ := NewIDOf[Alpha](base)
	idData, _ := json.Marshal(idOf)
	baseData, _ := json.Marshal(base)
	if string(idData) != string(baseData) {
		t.Errorf("IDOf JSON %s != base JSON %s", idData, baseData)
	}
}

func TestIDOfJSONDecodeWrongPrefix(t *testing.T) {
	wrongBase := mustID(t, "B", 0, 1)
	data, _ := json.Marshal(wrongBase)
	var idOf IDOf[Alpha]
	if err := json.Unmarshal(data, &idOf); err == nil {
		t.Error("expected error decoding wrong-prefix JSON into IDOf[Alpha]")
	}
}

// Domain scenario

func TestDomainPageUser(t *testing.T) {
	page := mustID(t, "P", 1337, 100)
	if _, err := NewIDOf[Page](page); err != nil {
		t.Errorf("IDOf[Page] should accept P prefix: %v", err)
	}
	if _, err := NewIDOf[Page](mustID(t, "U", 0, 1)); !errors.Is(err, ErrWrongIDPrefix) {
		t.Error("IDOf[Page] should reject U prefix")
	}
	if _, err := NewIDOf[User](mustID(t, "U", 0, 5)); err != nil {
		t.Errorf("IDOf[User] should accept U prefix: %v", err)
	}

	// Same shard/identifier, different prefixes → different strings.
	pageBase := mustID(t, "P", 1, 1)
	userBase := mustID(t, "U", 1, 1)
	if pageBase.StringValue() == userBase.StringValue() {
		t.Error("different entity kinds should yield different strings")
	}
}
