package engine

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

// Config holds every tunable parameter: weights, thresholds, keywords, and brands.
type Config struct {
	Weights             map[string]int `json:"weights"`
	MaxSubdomains       int            `json:"max_subdomains"`
	PhishingKeywords    []string       `json:"phishing_keywords"`
	ThresholdSuspicious int            `json:"threshold_suspicious"`
	ThresholdPhishing   int            `json:"threshold_phishing"`
	Brands              []Brand        `json:"brands,omitempty"`
}

// configFile is the on-disk config shape; Brands is a pointer to tell absent from empty.
type configFile struct {
	Weights             map[string]int `json:"weights"`
	MaxSubdomains       int            `json:"max_subdomains"`
	PhishingKeywords    []string       `json:"phishing_keywords"`
	ThresholdSuspicious int            `json:"threshold_suspicious"`
	ThresholdPhishing   int            `json:"threshold_phishing"`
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
		PhishingKeywords:    f.PhishingKeywords,
		ThresholdSuspicious: f.ThresholdSuspicious,
		ThresholdPhishing:   f.ThresholdPhishing,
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

	return nil
}

// weightFor returns the configured weight for a feature ID, or zero when absent.
func (c Config) weightFor(id string) int {
	return c.Weights[id]
}
