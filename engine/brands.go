package engine

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

// Brand adalah satu merek yang sering ditiru phishing. OfficialDomains berisi
// registered domain (eTLD+1) saja, bukan URL atau subdomain.
//
// Strict=true berarti aliasnya kata umum yang lazim muncul di path sah
// (mis. "dana" di /dana/pensiun); F06 hanya mencocokkannya di host.
type Brand struct {
	Name            string   `json:"name"`
	Category        string   `json:"category"`
	Aliases         []string `json:"aliases"`
	OfficialDomains []string `json:"official_domains"`
	Strict          bool     `json:"strict"`
}

// brandsJSON adalah daftar brand Indonesia + global yang ikut ter-compile.
//
//go:embed brands.json
var brandsJSON []byte

// defaultBrands men-decode brands.json embedded menjadi slice baru.
func defaultBrands() ([]Brand, error) {
	brands, err := decodeBrands(brandsJSON)
	if err != nil {
		return nil, fmt.Errorf("default brands: %w", err)
	}
	return brands, nil
}

// decodeBrands men-decode array brand dan menolak field asing.
func decodeBrands(data []byte) ([]Brand, error) {
	var brands []Brand
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&brands); err != nil {
		return nil, fmt.Errorf("%w: decode brands JSON: %v", ErrInvalidConfig, err)
	}
	return brands, nil
}

// isOfficial melaporkan apakah domain adalah salah satu official_domains.
func (b Brand) isOfficial(domain string) bool {
	for _, d := range b.OfficialDomains {
		if d == domain {
			return true
		}
	}
	return false
}

// hasAlias melaporkan apakah token sama persis dengan salah satu alias.
func (b Brand) hasAlias(token string) bool {
	for _, a := range b.Aliases {
		if a == token {
			return true
		}
	}
	return false
}

// validateBrands memeriksa invariant daftar brand: nama terisi, minimal satu
// alias dan satu domain resmi, alias hanya a-z0-9, dan tidak ada alias yang
// dipakai dua brand (alias ganda membuat F06 ambigu).
func (c Config) validateBrands() error {
	if len(c.Brands) == 0 {
		return fmt.Errorf("%w: brands kosong", ErrInvalidConfig)
	}

	aliasOwner := make(map[string]string, len(c.Brands))
	for i, b := range c.Brands {
		if strings.TrimSpace(b.Name) == "" {
			return fmt.Errorf("%w: brands[%d] tanpa nama", ErrInvalidConfig, i)
		}
		if len(b.Aliases) == 0 {
			return fmt.Errorf("%w: brand %q tanpa alias", ErrInvalidConfig, b.Name)
		}
		if len(b.OfficialDomains) == 0 {
			return fmt.Errorf("%w: brand %q tanpa official_domains", ErrInvalidConfig, b.Name)
		}

		for _, a := range b.Aliases {
			if !isLowerAlnum(a) {
				return fmt.Errorf("%w: alias %q pada brand %q harus huruf kecil a-z0-9", ErrInvalidConfig, a, b.Name)
			}
			if owner, ok := aliasOwner[a]; ok {
				return fmt.Errorf("%w: alias %q dipakai brand %q dan %q", ErrInvalidConfig, a, owner, b.Name)
			}
			aliasOwner[a] = b.Name
		}

		for _, d := range b.OfficialDomains {
			if d == "" || d != strings.ToLower(d) || strings.ContainsAny(d, " /") {
				return fmt.Errorf("%w: official domain %q pada brand %q harus registered domain lowercase", ErrInvalidConfig, d, b.Name)
			}
		}
	}

	return nil
}

// isLowerAlnum melaporkan apakah s hanya berisi a-z dan 0-9 serta tidak kosong.
func isLowerAlnum(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}
