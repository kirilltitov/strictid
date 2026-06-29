package strictid

import (
	"encoding/json"
	"errors"
	"math/rand"
	"testing"

	"github.com/google/uuid"
)

// assertRoundTrip: UUID → ID → string → Parse → UUID, plus a version-preservation check.
func assertRoundTrip(t *testing.T, uuidStr string, expectedVersion byte) {
	t.Helper()
	u := uuid.MustParse(uuidStr)

	id, err := NewExternalUUID(u)
	if err != nil {
		t.Fatalf("NewExternalUUID(%s): %v", uuidStr, err)
	}
	if id.EntityKind() == "" || id.EntityKind()[0] != '_' {
		t.Errorf("external ID must carry '_' marker, got kind %q", id.EntityKind())
	}
	back, ok := id.ExternalUUID()
	if !ok || back != u {
		t.Fatalf("ExternalUUID() = %s ok=%v, want %s", back, ok, u)
	}

	restored, err := Parse(id.StringValue())
	if err != nil {
		t.Fatalf("Parse(%q): %v", id.StringValue(), err)
	}
	if restored != id {
		t.Errorf("string round-trip mismatch: %+v vs %+v", restored, id)
	}
	restoredUUID, ok := restored.ExternalUUID()
	if !ok || restoredUUID != u {
		t.Fatalf("restored ExternalUUID = %s ok=%v, want %s", restoredUUID, ok, u)
	}

	// version is the high nibble of the 7th byte (index 6)
	if v := restoredUUID[6] >> 4; v != expectedVersion {
		t.Errorf("version = %d, want %d", v, expectedVersion)
	}
}

func TestExternalUUIDByVersion(t *testing.T) {
	cases := []struct {
		s string
		v byte
	}{
		{"f47ac10b-58cc-1372-8567-0e02b2c3d479", 1},
		{"f47ac10b-58cc-2372-9567-0e02b2c3d479", 2},
		{"f47ac10b-58cc-3372-a567-0e02b2c3d479", 3},
		{"f47ac10b-58cc-4372-b567-0e02b2c3d479", 4},
		{"f47ac10b-58cc-5372-8567-0e02b2c3d479", 5},
		{"1ec9414c-232a-6b00-9c8a-9e6bdeced846", 6},
		{"017f22e2-79b0-7cc3-a8c4-dc0c0c07398f", 7},
		{"f47ac10b-58cc-8372-b567-0e02b2c3d479", 8},
	}
	for _, c := range cases {
		assertRoundTrip(t, c.s, c.v)
	}
}

func TestExternalUUIDRandomRoundTrip(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 2000; i++ {
		var b [16]byte
		rng.Read(b[:])
		u := uuid.UUID(b)

		id, err := NewExternalUUID(u)
		if err != nil {
			t.Fatalf("NewExternalUUID: %v", err)
		}
		back, ok := id.ExternalUUID()
		if !ok || back != u {
			t.Fatalf("pack/unpack bijection failed for %s", u)
		}

		restored, err := Parse(id.StringValue())
		if err != nil {
			t.Fatalf("Parse(%q): %v", id.StringValue(), err)
		}
		if restored != id {
			t.Fatalf("string round-trip failed for %s", u)
		}
	}
}

func TestPackUnpackBounds(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 2000; i++ {
		var b [16]byte
		rng.Read(b[:])
		u := uuid.UUID(b)

		tuple := pack(u)
		if tuple[2] > MaxIdentifier {
			t.Fatalf("identifier slot %d exceeds MaxIdentifier", tuple[2])
		}
		for _, v := range tuple {
			if v < 0 {
				t.Fatalf("sqids requires non-negative values, got %d", v)
			}
		}
		if unpack(tuple) != u {
			t.Fatalf("unpack(pack(%s)) mismatch", u)
		}
	}
}

func TestBoundaryUUIDs(t *testing.T) {
	for _, u := range []uuid.UUID{
		{}, // all zeros
		{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
	} {
		id, err := NewExternalUUID(u)
		if err != nil {
			t.Fatalf("NewExternalUUID(%s): %v", u, err)
		}
		back, ok := id.ExternalUUID()
		if !ok || back != u {
			t.Errorf("round-trip failed for boundary uuid %s", u)
		}
		restored, _ := Parse(id.StringValue())
		if ru, _ := restored.ExternalUUID(); ru != u {
			t.Errorf("string round-trip failed for boundary uuid %s", u)
		}
	}
}

func TestCustomExternalKind(t *testing.T) {
	u := uuid.New()
	id, err := NewExternalUUIDWithKind(u, "_X")
	if err != nil {
		t.Fatal(err)
	}
	if id.EntityKind() != "_X" {
		t.Errorf("EntityKind = %q, want _X", id.EntityKind())
	}
	if back, ok := id.ExternalUUID(); !ok || back != u {
		t.Errorf("ExternalUUID round-trip failed")
	}
	restored, _ := Parse(id.StringValue())
	if ru, ok := restored.ExternalUUID(); !ok || ru != u {
		t.Errorf("string round-trip failed for custom kind")
	}
}

func TestInvalidExternalKind(t *testing.T) {
	for _, k := range []string{"PL", "_", "_UU", "__"} {
		if _, err := NewExternalUUIDWithKind(uuid.New(), k); !errors.Is(err, ErrInvalidExternalEntityKind) {
			t.Errorf("kind %q: err = %v, want ErrInvalidExternalEntityKind", k, err)
		}
	}
}

func TestInternalIDNotExternal(t *testing.T) {
	id, _ := New(1337, 42, "P")
	if _, ok := id.ExternalUUID(); ok {
		t.Error("internal ID must not be external")
	}
	// an internal ID parses as before
	restored, err := Parse(id.StringValue())
	if err != nil {
		t.Fatal(err)
	}
	if restored.EntityKind() != "P" {
		t.Errorf("EntityKind = %q, want P", restored.EntityKind())
	}
	if _, ok := restored.ExternalUUID(); ok {
		t.Error("parsed internal ID must not be external")
	}
}

func TestExternalCodable(t *testing.T) {
	u := uuid.New()
	id, _ := NewExternalUUID(u)
	data, err := json.Marshal(id)
	if err != nil {
		t.Fatal(err)
	}
	var decoded ID
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded != id {
		t.Errorf("json round-trip mismatch")
	}
	if du, ok := decoded.ExternalUUID(); !ok || du != u {
		t.Errorf("decoded ExternalUUID = %s, want %s", du, u)
	}
}
