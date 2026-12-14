package tune

import (
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/med4ka/phishscan/engine"
)

// TestSearchDeterministic checks that the same seed writes byte-identical configs.
func TestSearchDeterministic(t *testing.T) {
	dir := t.TempDir()
	opts := Options{Dataset: "testdata/tune.csv", Name: "det", MaxFPR: 0.02, Folds: 3, Seed: 42}
	first := runSearch(t, dir, "a", opts)
	second := runSearch(t, dir, "b", opts)
	if !reflect.DeepEqual(first.Final, second.Final) {
		t.Errorf("same seed gave different results: %+v vs %+v", first.Final, second.Final)
	}
	cfgA, err := os.ReadFile(filepath.Join(dir, "cfg-a.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfgB, err := os.ReadFile(filepath.Join(dir, "cfg-b.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(cfgA) != string(cfgB) {
		t.Error("same seed wrote different config files")
	}
}

// runSearch executes one tuning run with distinct output names.
func runSearch(t *testing.T, dir, tag string, opts Options) Report {
	t.Helper()
	opts.ConfigOut = filepath.Join(dir, "cfg-"+tag+".json")
	opts.ReportOut = filepath.Join(dir, "search-"+tag+".json")
	report, err := Run(opts, io.Discard)
	if err != nil {
		t.Fatalf("Run(%s) error = %v", tag, err)
	}
	return report
}

// TestLoadRowsRejectsNonTuneSplit checks the contamination guard by panicking on test/all.
func TestLoadRowsRejectsNonTuneSplit(t *testing.T) {
	for _, split := range []string{"test", "all"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("loadRows(%q) did not panic", split)
				}
			}()
			_, _, _ = loadRows("testdata/tune.csv", split)
		}()
	}
}

// TestPrecomputeMatchesEngineScore checks that weighting the precomputed bits equals engine.Score.
func TestPrecomputeMatchesEngineScore(t *testing.T) {
	rows, _, err := loadRows("testdata/tune.csv", "tune")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := engine.DefaultConfig()
	if err != nil {
		t.Fatal(err)
	}
	samples, err := precompute(rows, cfg)
	if err != nil {
		t.Fatal(err)
	}
	weights := weightArray(cfg.Weights)
	for i, row := range rows {
		result, err := engine.Analyze(row.url, cfg)
		if err != nil {
			t.Fatalf("Analyze(%q) error = %v", row.url, err)
		}
		if got, want := scoreFor(samples[i], weights), result.Score; got != want {
			t.Errorf("%s precompute score = %d, engine score = %d", row.url, got, want)
		}
	}
}

// TestAssignFoldsStratified checks balanced folds with every row used once.
func TestAssignFoldsStratified(t *testing.T) {
	rows, _, err := loadRows("testdata/tune.csv", "tune")
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := engine.DefaultConfig()
	samples, err := precompute(rows, cfg)
	if err != nil {
		t.Fatal(err)
	}
	foldOf := assignFolds(samples, 3, rand.New(rand.NewPCG(1, 1)))
	phish := make([]int, 3)
	legit := make([]int, 3)
	for i, s := range samples {
		if s.label == 1 {
			phish[foldOf[i]]++
		} else {
			legit[foldOf[i]]++
		}
	}
	if slices.Max(phish)-slices.Min(phish) > 1 {
		t.Errorf("phishing folds unbalanced: %v", phish)
	}
	if slices.Max(legit)-slices.Min(legit) > 1 {
		t.Errorf("legit folds unbalanced: %v", legit)
	}
	total := 0
	for i := range phish {
		if phish[i] == 0 && legit[i] == 0 {
			t.Errorf("fold %d is empty", i)
		}
		total += phish[i] + legit[i]
	}
	if total != len(samples) {
		t.Errorf("fold assignment covered %d of %d rows", total, len(samples))
	}
}

// TestDisabledWeightForcedZero checks a disabled feature keeps weight 0 and a loadable config.
func TestDisabledWeightForcedZero(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "nohttps.json")
	report, err := Run(Options{
		Dataset: "testdata/tune.csv", Name: "nohttps", Disable: []string{"F08"},
		MaxFPR: 0.02, Folds: 2, Seed: 42,
		ConfigOut: cfgPath, ReportOut: filepath.Join(dir, "search.json"),
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if got := report.Final.Weights["F08"]; got != 0 {
		t.Errorf("F08 weight = %d, want 0", got)
	}
	cfg, err := engine.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig on tuned config: %v", err)
	}
	if cfg.Weights["F08"] != 0 || !slices.Contains(cfg.Disabled, "F08") || cfg.Version != 2 {
		t.Errorf("tuned config not as expected: version=%d wF08=%d disabled=%v", cfg.Version, cfg.Weights["F08"], cfg.Disabled)
	}
}

// TestFPRConstraint checks the search honours max-fpr on a fixture where it is reachable.
func TestFPRConstraint(t *testing.T) {
	dir := t.TempDir()
	report, err := Run(Options{
		Dataset: "testdata/tune.csv", Name: "fpr", MaxFPR: 0.02, Folds: 2, Seed: 42,
		ConfigOut: filepath.Join(dir, "cfg.json"), ReportOut: filepath.Join(dir, "search.json"),
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if !report.Final.Feasible {
		t.Fatalf("search found no candidate under FPR 0.02: %+v", report.Final.Tuned)
	}
	if report.Final.Tuned.FPR > 0.02 {
		t.Errorf("tuned FPR = %v, want <= 0.02", report.Final.Tuned.FPR)
	}
}

// TestBaseConfigChangesF04Bits checks a "host" base config drops path-only F04 hits.
func TestBaseConfigChangesF04Bits(t *testing.T) {
	rows, _, err := loadRows("testdata/scope.csv", "tune")
	if err != nil {
		t.Fatal(err)
	}
	hostCfg, err := engine.LoadConfig("testdata/base-host.json")
	if err != nil {
		t.Fatalf("LoadConfig(base-host) error = %v", err)
	}
	defaultCfg, err := engine.DefaultConfig()
	if err != nil {
		t.Fatal(err)
	}

	hostSamples, err := precompute(rows, hostCfg)
	if err != nil {
		t.Fatal(err)
	}
	pathSamples, err := precompute(rows, defaultCfg)
	if err != nil {
		t.Fatal(err)
	}

	const f04 = 3
	if pathSamples[0].triggered == nil || !slices.Contains(pathSamples[0].triggered, f04) {
		t.Fatalf("host_path should trigger F04 on %q, got %v", rows[0].url, pathSamples[0].triggered)
	}
	if slices.Contains(hostSamples[0].triggered, f04) {
		t.Errorf("host scope should ignore the path keyword on %q, got %v", rows[0].url, hostSamples[0].triggered)
	}
	if !slices.Contains(hostSamples[1].triggered, f04) {
		t.Errorf("host scope should keep the host keyword on %q, got %v", rows[1].url, hostSamples[1].triggered)
	}
	if reflect.DeepEqual(hostSamples, pathSamples) {
		t.Error("base config with keyword_scope host produced identical bits to host_path")
	}
}

// TestBaseConfigRun checks a full search on a host-scope base config keeps that scope.
func TestBaseConfigRun(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "cfg.json")
	report, err := Run(Options{
		Dataset: "testdata/scope.csv", Name: "scoped", BaseConfig: "testdata/base-host.json",
		MaxFPR: 0.5, Folds: 2, Seed: 42,
		ConfigOut: cfgPath, ReportOut: filepath.Join(dir, "search.json"),
	}, io.Discard)
	if err != nil {
		t.Fatalf("Run with base config error = %v", err)
	}
	if report.TuneRows != 4 {
		t.Errorf("TuneRows = %d, want 4", report.TuneRows)
	}
	cfg, err := engine.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig on tuned config: %v", err)
	}
	if cfg.KeywordScope != engine.KeywordScopeHost {
		t.Errorf("KeywordScope = %q, want %q", cfg.KeywordScope, engine.KeywordScopeHost)
	}
	if cfg.Version != 2 {
		t.Errorf("Version = %d, want 2", cfg.Version)
	}
}
