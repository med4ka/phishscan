package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/med4ka/phishscan/engine"
)

// baselineName is the reserved name of the embedded default config.
const baselineName = "baseline-v1"

// ErrConfigNotFound is returned when no config file matches a name.
var ErrConfigNotFound = errors.New("config tidak ditemukan")

// ErrConfigExists is returned when a user config name is already taken.
var ErrConfigExists = errors.New("nama config sudah dipakai")

// ErrBadName is returned when a config name fails validation.
var ErrBadName = errors.New("nama config tidak valid")

// configDir is the frozen config folder inside the data dir.
func (s *Server) configDir() string {
	return filepath.Join(s.dataDir, "configs")
}

// userConfigDir is the writable config folder inside the data dir.
func (s *Server) userConfigDir() string {
	return filepath.Join(s.dataDir, "configs", "user")
}

// validLookupName rejects names that could escape the config folders.
func validLookupName(name string) bool {
	return name != "" && !strings.ContainsAny(name, `/\`) && !strings.Contains(name, "..")
}

// configPath returns the path of a named config, or ErrConfigNotFound.
func (s *Server) configPath(name string) (string, error) {
	if !validLookupName(name) {
		return "", ErrBadName
	}
	for _, dir := range []string{s.userConfigDir(), s.configDir()} {
		path := filepath.Join(dir, name+".json")
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
	}
	return "", ErrConfigNotFound
}

// frozenConfig reports whether name comes from the frozen set.
func (s *Server) frozenConfig(name string) bool {
	if name == baselineName {
		return true
	}
	_, err := os.Stat(filepath.Join(s.configDir(), name+".json"))
	return err == nil
}

// loadNamedConfig resolves a config name to a validated config.
func (s *Server) loadNamedConfig(name string) (engine.Config, error) {
	if name == "" {
		name = defaultConfigName
	}
	if name == baselineName {
		return engine.DefaultConfig()
	}
	path, err := s.configPath(name)
	if err != nil {
		return engine.Config{}, err
	}
	return engine.LoadConfig(path)
}

// decodeInlineConfig validates config bytes through the same engine path as a file.
func decodeInlineConfig(data []byte) (engine.Config, error) {
	file, err := os.CreateTemp("", "phishscan-config-*.json")
	if err != nil {
		return engine.Config{}, err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(data); err != nil {
		file.Close()
		return engine.Config{}, err
	}
	if err := file.Close(); err != nil {
		return engine.Config{}, err
	}
	return engine.LoadConfig(file.Name())
}

// configRef is the short config descriptor returned with a scan.
type configRef struct {
	Name                string `json:"name"`
	Version             int    `json:"version"`
	ThresholdSuspicious int    `json:"threshold_suspicious"`
	ThresholdPhishing   int    `json:"threshold_phishing"`
}

// newConfigRef builds the descriptor for one loaded config.
func newConfigRef(name string, cfg engine.Config) configRef {
	return configRef{
		Name:                name,
		Version:             cfg.Version,
		ThresholdSuspicious: cfg.ThresholdSuspicious,
		ThresholdPhishing:   cfg.ThresholdPhishing,
	}
}

// resolveConfig loads the config named by name or the inline payload, preferring inline.
func (s *Server) resolveConfig(name string, inline json.RawMessage) (engine.Config, string, error) {
	if len(inline) > 0 {
		cfg, err := decodeInlineConfig(inline)
		if err != nil {
			return engine.Config{}, "", fmt.Errorf("%w: %v", engine.ErrInvalidConfig, err)
		}
		return cfg, "inline", nil
	}
	if name == "" {
		name = defaultConfigName
	}
	cfg, err := s.loadNamedConfig(name)
	return cfg, name, err
}
