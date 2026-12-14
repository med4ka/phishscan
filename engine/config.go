package engine

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

// Config holds every tunable parameter: weights, thresholds, keywords, brands, and lists.
type Config struct {
	Weights             map[string]int `json:"weights"`
	MaxSubdomains       int            `json:"max_subdomains"`
	KeywordScope        string         `json:"keyword_scope"`
	PhishingKeywords    []string       `json:"phishing_keywords"`
	ThresholdSuspicious int            `json:"threshold_suspicious"`
	ThresholdPhishing   int            `json:"threshold_phishing"`
	Version             int            `json:"version"`
	Disabled            []string       `json:"disabled"`
	RiskyTLDs           []string       `json:"risky_tlds"`
	MaxURLLength        int            `json:"max_url_length"`
	MaxHostHyphens      int            `json:"max_host_hyphens"`
	Blacklist           []string       `json:"blacklist"`
	Brands              []Brand        `json:"brands,omitempty"`
}

// configFile is the on-disk config shape; Brands is a pointer to tell absent from empty.
type configFile struct {
	Weights             map[string]int `json:"weights"`
	MaxSubdomains       int            `json:"max_subdomains"`
	KeywordScope        *string        `json:"keyword_scope"`
	PhishingKeywords    []string       `json:"phishing_keywords"`
	ThresholdSuspicious int            `json:"threshold_suspicious"`
	ThresholdPhishing   int            `json:"threshold_phishing"`
	Version             *int           `json:"version"`
	Disabled            []string       `json:"disabled"`
	RiskyTLDs           []string       `json:"risky_tlds"`
	MaxURLLength        *int           `json:"max_url_length"`
	MaxHostHyphens      *int           `json:"max_host_hyphens"`
	Blacklist           []string       `json:"blacklist"`
	Brands              *[]Brand       `json:"brands,omitempty"`
}

// defaultConfigJSON is the baseline config compiled into the binary via go:embed.
//
//go:embed default_config.json
var defaultConfigJSON []byte

// minWeight, maxWeight, minScore, and maxScore bound weights and scores.
const (
	minWeight = 0
	maxWeight = 100
	minScore  = 0
	maxScore  = 100
)

// Default risky-TLD and length limits used when the config omits them.
const (
	DefaultVersion        = 1
	DefaultMaxURLLength   = 75
	DefaultMaxHostHyphens = 3
)

// Keyword scope values select where F04 looks for phishing keywords.
const (
	KeywordScopeHostPath = "host_path"
	KeywordScopeHost     = "host"
)

// DefaultKeywordScope keeps F04 matching both host and path when the key is absent.
const DefaultKeywordScope = KeywordScopeHostPath

// defaultRiskyTLDs is the risky TLD list used when the config omits risky_tlds.
var defaultRiskyTLDs = []string{
	"xyz", "top", "icu", "tk", "ml", "ga", "cf", "gq", "click", "buzz",
	"cyou", "rest", "monster", "cam", "loan", "work", "zip",
}

// ErrInvalidConfig is the base error for every config validation failure.
var ErrInvalidConfig = errors.New("config tidak valid")

// DefaultConfig returns a fresh baseline Config decoded from default_config.json.
func DefaultConfig() (Config, error) {
	cfg, err := decodeConfig(defaultConfigJSON)
	if err != nil {
		return Config{}, fmt.Errorf("default config: %w", err)
	}
	return cfg, nil
}

// LoadConfig reads, decodes, and validates a JSON config from path.
func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("baca config %q: %w", path, err)
	}

	cfg, err := decodeConfig(data)
	if err != nil {
		return Config{}, fmt.Errorf("config %q: %w", path, err)
	}
	return cfg, nil
}

// decodeConfig decodes and validates JSON, defaulting brands when the key is absent.
func decodeConfig(data []byte) (Config, error) {
	var f configFile
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return Config{}, fmt.Errorf("%w: decode JSON: %v", ErrInvalidConfig, err)
	}

	cfg := Config{
		Weights:             f.Weights,
		MaxSubdomains:       f.MaxSubdomains,
		KeywordScope:        DefaultKeywordScope,
		PhishingKeywords:    f.PhishingKeywords,
		ThresholdSuspicious: f.ThresholdSuspicious,
		ThresholdPhishing:   f.ThresholdPhishing,
		Disabled:            f.Disabled,
		RiskyTLDs:           f.RiskyTLDs,
		Blacklist:           f.Blacklist,
		Version:             DefaultVersion,
		MaxURLLength:        DefaultMaxURLLength,
		MaxHostHyphens:      DefaultMaxHostHyphens,
	}
	// Pointer fields: an absent key keeps the default, an explicit 0 stays 0 and fails validation.
	if f.KeywordScope != nil {
		cfg.KeywordScope = *f.KeywordScope
	}
	if f.Version != nil {
		cfg.Version = *f.Version
	}
	if f.MaxURLLength != nil {
		cfg.MaxURLLength = *f.MaxURLLength
	}
	if f.MaxHostHyphens != nil {
		cfg.MaxHostHyphens = *f.MaxHostHyphens
	}
	if cfg.Disabled == nil {
		cfg.Disabled = []string{}
	}
	if cfg.RiskyTLDs == nil {
		cfg.RiskyTLDs = append([]string{}, defaultRiskyTLDs...)
	}
	if cfg.Blacklist == nil {
		cfg.Blacklist = []string{}
	}
	if f.Brands != nil {
		cfg.Brands = *f.Brands
	} else {
		brands, err := defaultBrands()
		if err != nil {
			return Config{}, err
		}
		cfg.Brands = brands
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate checks all config invariants and wraps failures with ErrInvalidConfig.
func (c Config) Validate() error {
	if len(c.Weights) == 0 {
		return fmt.Errorf("%w: weights kosong", ErrInvalidConfig)
	}
	for id, w := range c.Weights {
		if w < minWeight || w > maxWeight {
			return fmt.Errorf("%w: bobot %s = %d, harus %d-%d", ErrInvalidConfig, id, w, minWeight, maxWeight)
		}
	}
	// Every registered feature needs an explicit weight, even if not yet implemented.
	for _, f := range Features {
		if _, ok := c.Weights[f.ID]; !ok {
			return fmt.Errorf("%w: bobot untuk fitur %s tidak ada", ErrInvalidConfig, f.ID)
		}
	}

	if c.MaxSubdomains < 0 {
		return fmt.Errorf("%w: max_subdomains = %d, tidak boleh negatif", ErrInvalidConfig, c.MaxSubdomains)
	}

	if c.ThresholdSuspicious < minScore || c.ThresholdSuspicious > maxScore {
		return fmt.Errorf("%w: threshold_suspicious = %d, harus %d-%d", ErrInvalidConfig, c.ThresholdSuspicious, minScore, maxScore)
	}
	if c.ThresholdPhishing < minScore || c.ThresholdPhishing > maxScore {
		return fmt.Errorf("%w: threshold_phishing = %d, harus %d-%d", ErrInvalidConfig, c.ThresholdPhishing, minScore, maxScore)
	}
	if c.ThresholdSuspicious >= c.ThresholdPhishing {
		return fmt.Errorf("%w: threshold_suspicious (%d) harus < threshold_phishing (%d)",
			ErrInvalidConfig, c.ThresholdSuspicious, c.ThresholdPhishing)
	}

	// An empty scope means the host_path default, so hand-built configs stay valid.
	switch c.KeywordScope {
	case "", KeywordScopeHostPath, KeywordScopeHost:
	default:
		return fmt.Errorf("%w: keyword_scope = %q harus %q atau %q",
			ErrInvalidConfig, c.KeywordScope, KeywordScopeHostPath, KeywordScopeHost)
	}

	if len(c.PhishingKeywords) == 0 {
		return fmt.Errorf("%w: phishing_keywords kosong", ErrInvalidConfig)
	}
	for i, kw := range c.PhishingKeywords {
		switch {
		case kw == "":
			return fmt.Errorf("%w: phishing_keywords[%d] kosong", ErrInvalidConfig, i)
		case kw != strings.TrimSpace(kw):
			return fmt.Errorf("%w: phishing_keywords[%d] = %q punya spasi di tepi", ErrInvalidConfig, i, kw)
		case kw != strings.ToLower(kw):
			return fmt.Errorf("%w: phishing_keywords[%d] = %q harus lowercase", ErrInvalidConfig, i, kw)
		}
	}

	if err := c.validateBrands(); err != nil {
		return err
	}

	return c.validateLists()
}

// weightFor returns the configured weight for a feature ID, or zero when absent.
func (c Config) weightFor(id string) int {
	return c.Weights[id]
}

// keywordScope returns the effective F04 scope, defaulting an unset field to host_path.
func (c Config) keywordScope() string {
	if c.KeywordScope == "" {
		return DefaultKeywordScope
	}
	return c.KeywordScope
}

// validateLists checks version, disabled IDs, risky TLDs, limits, and blacklist entries.
func (c Config) validateLists() error {
	if c.Version < 1 {
		return fmt.Errorf("%w: version = %d, harus >= 1", ErrInvalidConfig, c.Version)
	}

	known := make(map[string]struct{}, len(Features))
	for _, f := range Features {
		known[f.ID] = struct{}{}
	}
	for i, id := range c.Disabled {
		if _, ok := known[id]; !ok {
			return fmt.Errorf("%w: disabled[%d] = %q bukan ID fitur yang terdaftar", ErrInvalidConfig, i, id)
		}
	}

	if c.MaxURLLength < 1 {
		return fmt.Errorf("%w: max_url_length = %d, harus >= 1", ErrInvalidConfig, c.MaxURLLength)
	}
	if c.MaxHostHyphens < 1 {
		return fmt.Errorf("%w: max_host_hyphens = %d, harus >= 1", ErrInvalidConfig, c.MaxHostHyphens)
	}

	for i, tld := range c.RiskyTLDs {
		if tld == "" || tld != strings.TrimSpace(tld) || tld != strings.ToLower(tld) || strings.Contains(tld, ".") {
			return fmt.Errorf("%w: risky_tlds[%d] = %q harus lowercase tanpa titik", ErrInvalidConfig, i, tld)
		}
	}

	for i, entry := range c.Blacklist {
		if entry == "" || entry != strings.TrimSpace(entry) || entry != strings.ToLower(entry) {
			return fmt.Errorf("%w: blacklist[%d] = %q harus lowercase tanpa spasi", ErrInvalidConfig, i, entry)
		}
	}

	return nil
}

// isDisabled reports whether a feature ID is turned off in this config.
func (c Config) isDisabled(id string) bool {
	for _, d := range c.Disabled {
		if d == id {
			return true
		}
	}
	return false
}
