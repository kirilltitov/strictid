package strictid

import "sync"

// SeparatorMode selects how the separator between the entity prefix and the sqids body is
// rendered, and which separators Parse accepts.
//
// The prefix zone used to be padded with underscores up to PrefixSize (3) characters, so a
// one-character prefix was followed by two of them ("P__zuYa75Z5"). The modern format
// separates the prefix from the body with exactly one underscore ("P_zuYa75Z5"). Only
// one-character prefixes are affected: a two-character prefix ("PL_...") and an
// external-UUID prefix ("_U_...") are byte-identical in both formats.
//
// The modes form a migration ladder — StrictLegacy, Legacy, Modern, StrictModern — where
// every step is deployable while peers sit one step behind: teach every reader to accept
// both formats first, then flip the writers over, then optionally tighten back down once no
// legacy string is left anywhere.
//
// The zero value is Modern, the default.
type SeparatorMode int

const (
	// Modern renders one underscore and accepts both formats. The default.
	Modern SeparatorMode = iota
	// StrictModern renders one underscore and accepts the modern format only.
	StrictModern
	// Legacy renders the padded prefix zone ("P__...") and accepts both formats.
	Legacy
	// StrictLegacy renders the padded prefix zone and accepts the legacy format only.
	StrictLegacy
)

// String returns the mode name.
func (m SeparatorMode) String() string {
	switch m {
	case Modern:
		return "modern"
	case StrictModern:
		return "strictModern"
	case Legacy:
		return "legacy"
	case StrictLegacy:
		return "strictLegacy"
	default:
		return "SeparatorMode(unknown)"
	}
}

// RendersLegacyPadding reports whether new string values pad the prefix zone to PrefixSize.
func (m SeparatorMode) RendersLegacyPadding() bool { return m == Legacy || m == StrictLegacy }

// AcceptsLegacy reports whether Parse accepts the legacy padded separator.
func (m SeparatorMode) AcceptsLegacy() bool { return m != StrictModern }

// AcceptsModern reports whether Parse accepts the single-underscore separator.
func (m SeparatorMode) AcceptsModern() bool { return m != StrictLegacy }

// Configuration is everything about the string format that a deployment gets to choose: the
// alphabet bodies are spelled with, and the separator mode. The zero value is the default
// configuration (DefaultAlphabet, Modern).
type Configuration struct {
	// Alphabet is the symbols bodies are spelled with; nil means DefaultAlphabet.
	Alphabet *Alphabet
	// SeparatorMode selects which prefix separator is rendered and accepted.
	SeparatorMode SeparatorMode
}

// WithSeed returns the configuration with its alphabet permuted by Alphabet.Shuffled(seed).
// The seed itself is not retained — only the resulting order is.
func (c Configuration) WithSeed(seed string) Configuration {
	c.Alphabet = c.alphabet().Shuffled(seed)
	return c
}

func (c Configuration) alphabet() *Alphabet {
	if c.Alphabet == nil {
		return defaultAlphabet
	}
	return c.Alphabet
}

func (c Configuration) equal(other Configuration) bool {
	return c.SeparatorMode == other.SeparatorMode && c.alphabet().Equal(other.alphabet())
}

var (
	configMu        sync.RWMutex
	installed       Configuration
	installedIsBoot bool
)

// InstalledConfiguration returns the configuration installed by Bootstrap — the default one
// until Bootstrap says otherwise. Its Alphabet is never nil.
func InstalledConfiguration() Configuration {
	configMu.RLock()
	defer configMu.RUnlock()
	c := installed
	c.Alphabet = c.alphabet()
	return c
}

// Bootstrap installs the configuration for this process. Call it once, at startup, before
// creating or parsing any identifier; identifiers created before it are spelled with the
// default configuration.
//
// Bootstrapping the same configuration again does nothing. A different one returns
// ErrAlreadyBootstrapped, because identifiers already handed out would become unreadable —
// use BootstrapReplacing to say that you know and mean it.
func Bootstrap(c Configuration) error {
	configMu.Lock()
	defer configMu.Unlock()
	if installedIsBoot && !c.equal(installed) {
		return ErrAlreadyBootstrapped
	}
	installed = c
	installedIsBoot = true
	return nil
}

// BootstrapReplacing installs the configuration, replacing an already installed different one.
func BootstrapReplacing(c Configuration) {
	configMu.Lock()
	defer configMu.Unlock()
	installed = c
	installedIsBoot = true
}

// Option overrides one dimension of the installed configuration for a single call, which is
// how a process handles more than one format at a time.
type Option func(*Configuration)

// WithAlphabet makes a call use alphabet instead of the installed one.
func WithAlphabet(a *Alphabet) Option {
	return func(c *Configuration) { c.Alphabet = a }
}

// WithSeparatorMode makes a call use mode instead of the installed separator mode.
func WithSeparatorMode(m SeparatorMode) Option {
	return func(c *Configuration) { c.SeparatorMode = m }
}

// resolve applies the per-call options on top of the installed configuration.
func resolve(opts []Option) Configuration {
	c := InstalledConfiguration()
	for _, o := range opts {
		o(&c)
	}
	c.Alphabet = c.alphabet()
	return c
}
