package server

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/med4ka/phishscan/engine"
	"github.com/med4ka/phishscan/eval"
)

// maxErrorRows caps the error list returned for a tune run.
const maxErrorRows = 200

// evalCache keeps decoded eval JSON per path, refreshed when mtime changes.
type evalCache struct {
	mu      sync.Mutex
	entries map[string]cacheEntry
}

// cacheEntry is one cached file with its modification time and size.
type cacheEntry struct {
	modTime time.Time
	size    int64
	value   any
}

// runSummary is one row of GET /api/eval/runs.
type runSummary struct {
	Name          string          `json:"name"`
	Split         string          `json:"split"`
	ConfigName    string          `json:"config_name"`
	DatasetSHA256 string          `json:"dataset_sha256"`
	Unparseable   int             `json:"unparseable"`
	Strict        eval.Metric     `json:"strict"`
	Lenient       eval.Metric     `json:"lenient"`
	HasSearch     bool            `json:"has_search"`
	HasAblation   bool            `json:"has_ablation"`
	BySlice       []eval.SliceRow `json:"by_slice"`
}

// evalDir is the eval folder inside the data dir.
func (s *Server) evalDir() string {
	return filepath.Join(s.dataDir, "eval")
}

// cached decodes path into a fresh value of type newValue(), reusing the cache when unchanged.
func (c *evalCache) cached(path string, newValue func() any) (any, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if entry, ok := c.entries[path]; ok && entry.modTime.Equal(info.ModTime()) && entry.size == info.Size() {
		return entry.value, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	value := newValue()
	if err := json.Unmarshal(data, value); err != nil {
		return nil, fmt.Errorf("urai %q: %w", path, err)
	}
	c.entries[path] = cacheEntry{modTime: info.ModTime(), size: info.Size(), value: value}
	return value, nil
}

// loadReport returns one decoded eval report.
func (s *Server) loadReport(name string) (eval.Report, error) {
	if !validLookupName(name) {
		return eval.Report{}, ErrBadName
	}
	path := filepath.Join(s.evalDir(), name+".json")
	value, err := s.cache.cached(path, func() any { return new(eval.Report) })
	if err != nil {
		return eval.Report{}, err
	}
	return *value.(*eval.Report), nil
}

// loadRaw returns one decoded generic JSON file.
func (s *Server) loadRaw(path string) (any, error) {
	return s.cache.cached(path, func() any { return new(any) })
}

// runNames lists the main run names, skipping search, ablation, and error files.
func (s *Server) runNames() ([]string, error) {
	entries, err := os.ReadDir(s.evalDir())
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		fileName := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(fileName, ".json") {
			continue
		}
		if strings.HasSuffix(fileName, ".search.json") || strings.HasSuffix(fileName, ".ablation.json") {
			continue
		}
		names = append(names, strings.TrimSuffix(fileName, ".json"))
	}
	sort.Strings(names)
	return names, nil
}

// normalizeConfig fills the fields whose empty value means the engine default.
func normalizeConfig(cfg engine.Config) engine.Config {
	if cfg.KeywordScope == "" {
		cfg.KeywordScope = engine.DefaultKeywordScope
	}
	return cfg
}

// configNameFor finds the config file name whose content equals cfg.
func (s *Server) configNameFor(cfg engine.Config) string {
	cfg = normalizeConfig(cfg)
	if base, err := engine.DefaultConfig(); err == nil && reflect.DeepEqual(normalizeConfig(base), cfg) {
		return baselineName
	}
	for _, dir := range []string{s.configDir(), s.userConfigDir()} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
				continue
			}
			other, err := engine.LoadConfig(filepath.Join(dir, entry.Name()))
			if err != nil {
				continue
			}
			if reflect.DeepEqual(normalizeConfig(other), cfg) {
				return strings.TrimSuffix(entry.Name(), ".json")
			}
		}
	}
	return "inline"
}

// hasEvalFile reports whether the related file for name exists.
func (s *Server) hasEvalFile(name, suffix string) bool {
	info, err := os.Stat(filepath.Join(s.evalDir(), name+suffix))
	return err == nil && !info.IsDir()
}

// handleEvalRuns lists every main run as a compact summary.
func (s *Server) handleEvalRuns(w http.ResponseWriter, r *http.Request) {
	names, err := s.runNames()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "gagal membaca folder eval")
		return
	}
	out := make([]runSummary, 0, len(names))
	for _, name := range names {
		report, err := s.loadReport(name)
		if err != nil {
			s.log.Warn("run dilewati", "name", name, "error", err)
			continue
		}
		out = append(out, runSummary{
			Name:          report.Name,
			Split:         report.Split,
			ConfigName:    s.configNameFor(report.Config),
			DatasetSHA256: report.DatasetSHA256,
			Unparseable:   report.Unparseable,
			Strict:        report.Metrics.Strict,
			Lenient:       report.Metrics.Lenient,
			HasSearch:     s.hasEvalFile(name, ".search.json"),
			HasAblation:   s.hasEvalFile(name, ".ablation.json"),
			BySlice:       report.BySlice,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// handleEvalRun returns one full run report.
func (s *Server) handleEvalRun(w http.ResponseWriter, r *http.Request) {
	report, err := s.loadReport(r.PathValue("name"))
	if err != nil {
		writeError(w, http.StatusNotFound, "run tidak ditemukan")
		return
	}
	writeJSON(w, http.StatusOK, report)
}

// handleEvalRelated serves the search or ablation file of one run.
func (s *Server) handleEvalRelated(suffix, missing string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		if !validLookupName(name) {
			writeError(w, http.StatusNotFound, missing)
			return
		}
		path := filepath.Join(s.evalDir(), name+suffix)
		value, err := s.loadRaw(path)
		if err != nil {
			writeError(w, http.StatusNotFound, missing)
			return
		}
		writeJSON(w, http.StatusOK, value)
	}
}

// handleEvalErrors returns the strict error list, but only for the tune split.
func (s *Server) handleEvalErrors(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	report, err := s.loadReport(name)
	if err != nil {
		writeError(w, http.StatusNotFound, "run tidak ditemukan")
		return
	}
	if report.Split != "tune" {
		writeError(w, http.StatusForbidden, "daftar error split test tidak ditampilkan")
		return
	}

	file, err := os.Open(filepath.Join(s.evalDir(), name+".errors.csv"))
	if err != nil {
		writeError(w, http.StatusNotFound, "daftar error tidak ada")
		return
	}
	defer file.Close()

	rows, err := readErrorRows(file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "gagal membaca daftar error")
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

// errorRow is one strict false positive or false negative from errors.csv.
type errorRow struct {
	URL      string `json:"url"`
	Label    string `json:"label"`
	Score    int    `json:"score"`
	Features string `json:"features"`
}

// readErrorRows parses at most maxErrorRows data rows from the CSV reader.
func readErrorRows(file *os.File) ([]errorRow, error) {
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	out := make([]errorRow, 0, min(len(records), maxErrorRows))
	for i, rec := range records {
		if i == 0 || len(out) >= maxErrorRows {
			continue
		}
		row := errorRow{}
		if len(rec) > 0 {
			row.URL = rec[0]
		}
		if len(rec) > 1 {
			row.Label = rec[1]
		}
		if len(rec) > 2 {
			row.Score, _ = strconv.Atoi(rec[2])
		}
		if len(rec) > 3 {
			row.Features = rec[3]
		}
		out = append(out, row)
	}
	return out, nil
}

// handleDatasetMeta returns data/dataset.meta.json verbatim.
func (s *Server) handleDatasetMeta(w http.ResponseWriter, r *http.Request) {
	value, err := s.loadRaw(filepath.Join(s.dataDir, "dataset.meta.json"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeError(w, http.StatusNotFound, "dataset.meta.json tidak ada")
			return
		}
		writeError(w, http.StatusInternalServerError, "gagal membaca dataset.meta.json")
		return
	}
	writeJSON(w, http.StatusOK, value)
}
