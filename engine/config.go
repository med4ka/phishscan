package engine

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

// Config menampung semua parameter yang boleh diubah tanpa menyentuh kode
// fitur: bobot per fitur, ambang subdomain, daftar kata pancingan, daftar
// brand, dan threshold label (rules.md B.4).
type Config struct {
	Weights             map[string]int `json:"weights"`
	MaxSubdomains       int            `json:"max_subdomains"`
	PhishingKeywords    []string       `json:"phishing_keywords"`
	ThresholdSuspicious int            `json:"threshold_suspicious"`
	ThresholdPhishing   int            `json:"threshold_phishing"`
	Brands              []Brand        `json:"brands,omitempty"`
}

// configFile adalah bentuk file config di disk. Brands memakai pointer supaya
// bisa membedakan "key tidak ada" (pakai brand default) dari "key ada tapi
// kosong" (config tidak valid).
type configFile struct {
	Weights             map[string]int `json:"weights"`
	MaxSubdomains       int            `json:"max_subdomains"`
	PhishingKeywords    []string       `json:"phishing_keywords"`
	ThresholdSuspicious int            `json:"threshold_suspicious"`
	ThresholdPhishing   int            `json:"threshold_phishing"`
	Brands              *[]Brand       `json:"brands,omitempty"`
}

// defaultConfigJSON adalah konfigurasi baseline yang ikut ter-compile ke
// binary, sehingga CLI dan server selalu punya config tanpa file eksternal.
//
//go:embed default_config.json
var defaultConfigJSON []byte

// nilai batas yang dipakai validasi.
const (
	minWeight = 0
	maxWeight = 100
	minScore  = 0
	maxScore  = 100
)

// ErrInvalidConfig adalah error dasar untuk semua kegagalan validasi config.
var ErrInvalidConfig = errors.New("config tidak valid")

// DefaultConfig mengembalikan config baseline hasil decode default_config.json.
// Map dan slice baru dialokasikan tiap panggilan, jadi pemanggil bebas
// memodifikasinya tanpa merusak config default.
func DefaultConfig() (Config, error) {
	cfg, err := decodeConfig(defaultConfigJSON)
	if err != nil {
		return Config{}, fmt.Errorf("default config: %w", err)
	}
	return cfg, nil
}

// LoadConfig membaca config dari file JSON di path lalu memvalidasinya.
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

// decodeConfig melakukan decode JSON + validasi. Field asing ditolak supaya
// salah tulis nama field (mis. "weight" vs "weights") cepat ketahuan.
// Bila file tidak memuat "brands", daftar brand default dari brands.json dipakai.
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

// Validate memeriksa seluruh invariant config. Semua error dibungkus dengan
// ErrInvalidConfig agar pemanggil bisa membedakan salah config dari error I/O.
func (c Config) Validate() error {
	if len(c.Weights) == 0 {
		return fmt.Errorf("%w: weights kosong", ErrInvalidConfig)
	}
	for id, w := range c.Weights {
		if w < minWeight || w > maxWeight {
			return fmt.Errorf("%w: bobot %s = %d, harus %d-%d", ErrInvalidConfig, id, w, minWeight, maxWeight)
		}
	}
	// Setiap fitur yang terdaftar wajib punya bobot eksplisit. Key lain
	// (mis. F05-F10 sebelum diimplementasikan) dibiarkan agar config lama
	// tetap valid saat fitur ditambahkan bertahap.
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

// weightFor mengembalikan bobot berlaku untuk fitur id. Config tanpa entri
// untuk id menghasilkan 0; validasi normal mencegah ini terjadi.
func (c Config) weightFor(id string) int {
	return c.Weights[id]
}
