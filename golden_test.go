package strictid

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Golden vectors with hardcoded expected strings. They pin down the canonical encoding
// (alphabet, minimum length, sqids algorithm) so the output cannot drift unnoticed.

func TestGoldenAlphabet(t *testing.T) {
	if DefaultAlphabet().String() != "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz" {
		t.Fatalf("alphabet mismatch: %q", DefaultAlphabet())
	}
	if DefaultAlphabet().Len() != 62 {
		t.Fatalf("alphabet size = %d, want 62", DefaultAlphabet().Len())
	}
	if AllowedSymbols != "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz!\"#$%&'()*+,-./:;<=>?@[\\]^`{|}~" {
		t.Fatalf("allowed symbols mismatch: %q", AllowedSymbols)
	}
	if MinLength != 6 {
		t.Fatalf("minLength = %d, want 6", MinLength)
	}
	if MaxIdentifier != 9_007_199_254_740_991 {
		t.Fatalf("maxIdentifier = %d", MaxIdentifier)
	}
}

func TestGoldenBytesSum(t *testing.T) {
	cases := map[string]int64{
		"H": 72, "PL": 156, "P": 80, "T": 84, "U": 85, "_U": 180, "_X": 183,
	}
	for k, want := range cases {
		if got := bytesSum(k); got != want {
			t.Errorf("bytesSum(%q) = %d, want %d", k, got, want)
		}
	}
}

type goldenVec struct {
	shard, id int64
	kind      string
	legacy    string
	modern    string
	raw       [3]int64
}

// The legacy spelling pads the prefix zone to PrefixSize characters; the modern one uses a
// single separator underscore. The body is identical, and two-character prefixes are
// byte-identical in both. The vectors are shared with the Swift StrictID library.
var goldenVecs = []goldenVec{
	{0, 0, "T", "T__wsVco91", "T_wsVco91", [3]int64{0, 84, 0}},
	{0, 1, "P", "P__mfWECMA", "P_mfWECMA", [3]int64{0, 80, 1}},
	{0, 9007199254740991, "T", "T__3TE4dHokVx6vKvb", "T_3TE4dHokVx6vKvb", [3]int64{0, 84, 9007199254740991}},
	{1000000, 999999, "P", "P__CfTFObGXeZxrN", "P_CfTFObGXeZxrN", [3]int64{1000000, 80, 999999}},
	{1234567890123, 9007199254000000, "T", "T__M2p1Twud4ecYeDQ45tsLf", "T_M2p1Twud4ecYeDQ45tsLf", [3]int64{1234567890123, 84, 9007199254000000}},
	{1234567890, 9876543210, "PL", "PL_lDm0uwOeWd1aU9uIj", "PL_lDm0uwOeWd1aU9uIj", [3]int64{1234567890, 156, 9876543210}},
	{1337, 42, "P", "P__zuYa75Z5", "P_zuYa75Z5", [3]int64{1337, 80, 42}},
	{1337, 99999, "H", "H__rTBmQRi9v2", "H_rTBmQRi9v2", [3]int64{1337, 72, 99999}},
	{42, 1000, "H", "H__kCzaLTO5", "H_kCzaLTO5", [3]int64{42, 72, 1000}},
	{999, 12345, "PL", "PL_0mqtJaT7NR", "PL_0mqtJaT7NR", [3]int64{999, 156, 12345}},
}

func TestGoldenIDs(t *testing.T) {
	for _, v := range goldenVecs {
		for _, mode := range []SeparatorMode{Modern, StrictModern, Legacy, StrictLegacy} {
			want := v.modern
			if mode.RendersLegacyPadding() {
				want = v.legacy
			}
			got, err := New(v.shard, v.id, v.kind, WithSeparatorMode(mode))
			if err != nil {
				t.Fatalf("New(%d,%d,%q,%v): %v", v.shard, v.id, v.kind, mode, err)
			}
			if got.StringValue() != want {
				t.Errorf("New(%d,%d,%q,%v).StringValue() = %q, want %q", v.shard, v.id, v.kind, mode, got.StringValue(), want)
			}
			if got.RawValues() != v.raw {
				t.Errorf("New(%d,%d,%q).RawValues() = %v, want %v", v.shard, v.id, v.kind, got.RawValues(), v.raw)
			}
			// parsing back with the same mode must yield the same ID, spelling included
			parsed, err := Parse(want, WithSeparatorMode(mode))
			if err != nil {
				t.Fatalf("Parse(%q, %v): %v", want, mode, err)
			}
			if parsed != got {
				t.Errorf("Parse(%q, %v) != New(...): %+v vs %+v", want, mode, parsed, got)
			}
		}
	}
}

// Without options the default configuration applies: Modern renders one underscore.
func TestGoldenDefaultsToModern(t *testing.T) {
	for _, v := range goldenVecs {
		got, err := New(v.shard, v.id, v.kind)
		if err != nil {
			t.Fatal(err)
		}
		if got.StringValue() != v.modern {
			t.Errorf("New(%d,%d,%q) = %q, want %q", v.shard, v.id, v.kind, got.StringValue(), v.modern)
		}
	}
}

func TestGoldenExternalUUID(t *testing.T) {
	type vec struct {
		uuidStr string
		str     string
		raw     [3]int64
	}
	vecs := []vec{
		{"00000000-0000-0000-0000-000000000000", "_U_brd1jN", [3]int64{0, 0, 0}},
		{"017f22e2-79b0-7cc3-a8c4-dc0c0c07398f", "_U_yE7ZdlvmErxz0ODyLoChboOa", [3]int64{6495697866464582, 24520, 1367844206360975}},
		{"f47ac10b-58cc-4372-b567-0e02b2c3d479", "_U_fa33IoDBnFpwLjvPyqgSHXkrU", [3]int64{2351607909684651, 4005552, 1985729588876409}},
		{"ffffffff-ffff-ffff-ffff-ffffffffffff", "_U_p1p4dV0i05G18w7WxpsHE3G3w", [3]int64{9007199254740991, 4194303, 9007199254740991}},
	}
	for _, v := range vecs {
		u := uuid.MustParse(v.uuidStr)
		if got := pack(u); got != v.raw {
			t.Errorf("pack(%s) = %v, want %v", v.uuidStr, got, v.raw)
		}
		id, err := NewExternalUUID(u)
		if err != nil {
			t.Fatalf("NewExternalUUID(%s): %v", v.uuidStr, err)
		}
		if id.StringValue() != v.str {
			t.Errorf("NewExternalUUID(%s).StringValue() = %q, want %q", v.uuidStr, id.StringValue(), v.str)
		}
		back, ok := id.ExternalUUID()
		if !ok || back != u {
			t.Errorf("ExternalUUID round-trip failed for %s: got %s ok=%v", v.uuidStr, back, ok)
		}
	}
}

func TestGoldenSeededGenerator(t *testing.T) {
	// FNV-1a over the seed's UTF-8 bytes, then SplitMix64. An empty seed leaves the FNV offset
	// basis as the state. The vectors are shared with the Swift StrictID library.
	empty := newSeededGenerator("")
	for i, want := range []uint64{14_087_677_454_934_409_008, 1_156_539_639_830_188_822, 6_107_907_394_010_225_435} {
		if got := empty.next(); got != want {
			t.Errorf("empty seed, output %d = %d, want %d", i, got, want)
		}
	}
	seeded := newSeededGenerator("hunter2")
	for i, want := range []uint64{10_347_347_011_796_497_037, 6_732_178_486_399_285_810, 6_619_118_641_959_921_864} {
		if got := seeded.next(); got != want {
			t.Errorf("hunter2, output %d = %d, want %d", i, got, want)
		}
	}
}

func TestGoldenSeededAlphabets(t *testing.T) {
	cases := map[string]string{
		"hunter2": "cmRaEp0BygGkbesDjwKT7CuNqIY9XUzWn28P4HVtxZifdSMoQ5lv6FAJhrLO31",
		"GkPmS0/HH5Sb4pOXwm+3RCkuVezYX5B8AeAvXtnGqBQ=": "hWbxgRa7st5j0zZFo2eCnqX9Jfd4EUl86TvG3V1wrYBSOkHyApmLcKIPDiQMuN",
	}
	for seed, want := range cases {
		if got := DefaultAlphabet().Shuffled(seed).String(); got != want {
			t.Errorf("Shuffled(%q) = %q, want %q", seed, got, want)
		}
	}
}

func TestGoldenCustomAlphabetIDs(t *testing.T) {
	seeded := DefaultAlphabet().Shuffled("hunter2")
	id, err := New(1337, 42, "P", WithAlphabet(seeded))
	if err != nil || id.StringValue() != "P_muvLYumk" {
		t.Errorf("seeded = %v, %v; want P_muvLYumk", id, err)
	}

	hex, _ := NewAlphabet("0123456789abcdef")
	smallest, _ := NewAlphabet("abc")
	widest, err := NewAlphabet(AllowedSymbols)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		a    *Alphabet
		want string
	}{
		{hex, "O_bd747ae812"},
		{smallest, "O_ccccbbccbbbbabbccccccbbbccb"},
		{widest, "O_C[4<KD}u"},
	} {
		got, err := New(7, 12345, "O", WithAlphabet(c.a))
		if err != nil || got.StringValue() != c.want {
			t.Errorf("alphabet %q: %v, %v; want %q", c.a, got, err, c.want)
		}
		back, err := Parse(c.want, WithAlphabet(c.a))
		if err != nil || back != got {
			t.Errorf("alphabet %q: parse back = %v, %v", c.a, back, err)
		}
	}

	u := uuid.MustParse("f47ac10b-58cc-4372-b567-0e02b2c3d479")
	ext, err := NewExternalUUID(u, WithAlphabet(hex))
	if err != nil || ext.StringValue() != "_U_ed6dc3f578f97b01b291d15b95cc065a909a1" {
		t.Errorf("external with hex alphabet = %v, %v", ext, err)
	}
	if !strings.HasPrefix(ext.StringValue(), "_U_") {
		t.Error("external prefix lost")
	}
}
