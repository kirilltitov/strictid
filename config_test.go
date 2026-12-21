package strictid

import (
	"errors"
	"testing"
)

// These tests install a process-wide configuration, so they must not run in parallel with
// anything and restore the default afterwards.
func restoreDefault(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		configMu.Lock()
		installed = Configuration{}
		installedIsBoot = false
		configMu.Unlock()
	})
}

func TestDefaultConfiguration(t *testing.T) {
	c := InstalledConfiguration()
	if c.SeparatorMode != Modern || !c.Alphabet.Equal(DefaultAlphabet()) {
		t.Errorf("default configuration = %+v", c)
	}
}

func TestBootstrapAppliesToCallsWithoutOptions(t *testing.T) {
	restoreDefault(t)
	if err := Bootstrap(Configuration{SeparatorMode: Legacy}); err != nil {
		t.Fatal(err)
	}
	id, _ := New(1337, 42, "P")
	if id.StringValue() != legacySingle {
		t.Errorf("New = %q, want %q", id, legacySingle)
	}
	// a per-call option overrides just its own dimension
	id, _ = New(1337, 42, "P", WithSeparatorMode(Modern))
	if id.StringValue() != modernSingle {
		t.Errorf("override = %q, want %q", id, modernSingle)
	}
	var viaText ID
	if err := viaText.UnmarshalText([]byte(modernSingle)); err != nil || viaText.StringValue() != modernSingle {
		t.Errorf("UnmarshalText = %v, %v", viaText, err)
	}
}

func TestBootstrapWithSeed(t *testing.T) {
	restoreDefault(t)
	cfg := Configuration{}.WithSeed("hunter2")
	if err := Bootstrap(cfg); err != nil {
		t.Fatal(err)
	}
	id, _ := New(1337, 42, "P")
	if id.StringValue() != "P_muvLYumk" {
		t.Errorf("seeded New = %q", id)
	}
	if got := InstalledConfiguration().Alphabet.String(); got != DefaultAlphabet().Shuffled("hunter2").String() {
		t.Errorf("installed alphabet = %q", got)
	}
}

func TestBootstrapIdempotentAndConflicting(t *testing.T) {
	restoreDefault(t)
	if err := Bootstrap(Configuration{SeparatorMode: Legacy}); err != nil {
		t.Fatal(err)
	}
	// the very same configuration again (nil alphabet and the explicit default are the same)
	if err := Bootstrap(Configuration{SeparatorMode: Legacy, Alphabet: DefaultAlphabet()}); err != nil {
		t.Errorf("re-bootstrapping the same configuration: %v", err)
	}
	if err := Bootstrap(Configuration{SeparatorMode: Modern}); !errors.Is(err, ErrAlreadyBootstrapped) {
		t.Errorf("err = %v, want ErrAlreadyBootstrapped", err)
	}
	if got := InstalledConfiguration().SeparatorMode; got != Legacy {
		t.Errorf("a refused bootstrap changed the configuration to %v", got)
	}
	BootstrapReplacing(Configuration{SeparatorMode: StrictModern})
	if got := InstalledConfiguration().SeparatorMode; got != StrictModern {
		t.Errorf("BootstrapReplacing: %v", got)
	}
}
