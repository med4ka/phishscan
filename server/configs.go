package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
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
		return engine.Config{}, fmt.Errorf("%w: %v", engine.ErrInvalidConfig, err)
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(data); err != nil {
		file.Close()
		return engine.Config{}, fmt.Errorf("%w: %v", engine.ErrInvalidConfig, err)
	}
	if err := file.Close(); err != nil {
		return engine.Config{}, fmt.Errorf("%w: %v", engine.ErrInvalidConfig, err)
	}
	cfg, err := engine.LoadConfig(file.Name())
	if err != nil {
		// Hide the temp path so the message stays stable and leak-free.
		msg := strings.ReplaceAll(err.Error(), strconv.Quote(file.Name()), `"config_inline"`)
		msg = strings.ReplaceAll(msg, file.Name(), "config_inline")
		msg = strings.TrimPrefix(msg, `config "config_inline": `)
		return engine.Config{}, invalidConfigError{msg: msg}
	}
	return cfg, nil
}

// invalidConfigError carries a cleaned engine message and still matches engine.ErrInvalidConfig.
type invalidConfigError struct{ msg string }

// Error returns the cleaned config validation message.
func (e invalidConfigError) Error() string { return e.msg }

// Is matches engine.ErrInvalidConfig so callers keep one error switch.
func (e invalidConfigError) Is(target error) bool { return target == engine.ErrInvalidConfig }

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
			return engine.Config{}, "", err
		}
		return cfg, "inline", nil
	}
	if name == "" {
		name = defaultConfigName
	}
	cfg, err := s.loadNamedConfig(name)
	return cfg, name, err
}

// configNamePattern is the allowed shape of a newly created user config name.
var configNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{2,39}$`)

// configSummary is one row of the config list and create responses.
type configSummary struct {
	Name                string   `json:"name"`
	Version             int      `json:"version"`
	Frozen              bool     `json:"frozen"`
	Disabled            []string `json:"disabled"`
	ThresholdSuspicious int      `json:"threshold_suspicious"`
	ThresholdPhishing   int      `json:"threshold_phishing"`
	KeywordScope        string   `json:"keyword_scope"`
}

// summaryOf builds the list row for one loaded config.
func summaryOf(name string, frozen bool, cfg engine.Config) configSummary {
	disabled := cfg.Disabled
	if disabled == nil {
		disabled = []string{}
	}
	return configSummary{
		Name:                name,
		Version:             cfg.Version,
		Frozen:              frozen,
		Disabled:            disabled,
		ThresholdSuspicious: cfg.ThresholdSuspicious,
		ThresholdPhishing:   cfg.ThresholdPhishing,
		KeywordScope:        cfg.KeywordScope,
	}
}

// handleConfigList lists the embedded, frozen, and user configs.
func (s *Server) handleConfigList(w http.ResponseWriter, r *http.Request) {
	out := make([]configSummary, 0, 8)
	if cfg, err := engine.DefaultConfig(); err == nil {
		out = append(out, summaryOf(baselineName, true, cfg))
	}
	seen := map[string]bool{baselineName: true}
	for _, dir := range []struct {
		path   string
		frozen bool
	}{{s.configDir(), true}, {s.userConfigDir(), false}} {
		entries, err := os.ReadDir(dir.path)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := strings.TrimSuffix(entry.Name(), ".json")
			if entry.IsDir() || name == entry.Name() || seen[name] {
				continue
			}
			cfg, err := engine.LoadConfig(filepath.Join(dir.path, entry.Name()))
			if err != nil {
				s.log.Warn("config dilewati", "file", entry.Name(), "error", err)
				continue
			}
			seen[name] = true
			out = append(out, summaryOf(name, dir.frozen, cfg))
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// handleConfigGet returns one full config with its frozen flag.
func (s *Server) handleConfigGet(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	cfg, err := s.loadNamedConfig(name)
	if err != nil {
		writeConfigError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Name   string        `json:"name"`
		Frozen bool          `json:"frozen"`
		Config engine.Config `json:"config"`
	}{Name: name, Frozen: s.frozenConfig(name), Config: cfg})
}

// handleConfigCreate validates and stores a new user config.
func (s *Server) handleConfigCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name   string          `json:"name"`
		Config json.RawMessage `json:"config"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	if !configNamePattern.MatchString(req.Name) {
		writeError(w, http.StatusBadRequest, "nama config harus ^[a-z0-9][a-z0-9-]{2,39}$")
		return
	}
	if s.frozenConfig(req.Name) {
		writeError(w, http.StatusConflict, "config bawaan tidak bisa ditimpa")
		return
	}
	if _, err := os.Stat(filepath.Join(s.userConfigDir(), req.Name+".json")); err == nil {
		writeError(w, http.StatusConflict, "nama config sudah dipakai")
		return
	}
	cfg, err := decodeInlineConfig(req.Config)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "gagal menyimpan config")
		return
	}
	if err := os.MkdirAll(s.userConfigDir(), 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, "gagal menyimpan config")
		return
	}
	path := filepath.Join(s.userConfigDir(), req.Name+".json")
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		writeError(w, http.StatusInternalServerError, "gagal menyimpan config")
		return
	}
	writeJSON(w, http.StatusCreated, summaryOf(req.Name, false, cfg))
}
