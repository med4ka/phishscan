package dataset

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mustBuild builds with the fixture sources into a temp dir and returns the meta and CSV bytes.
func mustBuild(t *testing.T, mutate func(*BuildOptions)) (Meta, []byte, string) {
	t.Helper()
	dir := t.TempDir()
	out := filepath.Join(dir, "dataset.csv")
	opts := BuildOptions{
		Src:        filepath.Join("testdata", "src.csv"),
		URLCol:     "url",
		LabelCol:   "label",
		PhishValue: "0",
		LegitValue: "1",
		Manual:     filepath.Join("testdata", "manual.csv"),
		Tranco:     filepath.Join("testdata", "tranco.csv"),
		NTranco:    3,
		NPhish:     100,
		NLegit:     100,
		Seed:       42,
		Out:        out,
	}
	if mutate != nil {
		mutate(&opts)
	}
	meta, err := Build(opts)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read dataset: %v", err)
	}
	return meta, data, out
}

// TestBuildDeterministic requires byte-identical output for identical input and seed.
func TestBuildDeterministic(t *testing.T) {
	_, first, _ := mustBuild(t, nil)
	_, second, _ := mustBuild(t, nil)
	if !bytes.Equal(first, second) {
		t.Fatal("two builds with the same seed produced different bytes")
	}
	if len(first) == 0 {
		t.Fatal("dataset CSV is empty")
	}
}

// TestBuildSeedChangesOrder verifies the seed actually drives sampling once a limit applies.
func TestBuildSeedChangesOrder(t *testing.T) {
	_, first, _ := mustBuild(t, func(o *BuildOptions) { o.NPhish = 2 })
	_, second, _ := mustBuild(t, func(o *BuildOptions) { o.NPhish = 2; o.Seed = 7 })
	if bytes.Equal(first, second) {
		t.Fatal("different seeds produced the same sample")
	}
}

// TestBuildDedupeAndDrops counts duplicates and unparseable URLs per reason.
func TestBuildDedupeAndDrops(t *testing.T) {
	meta, data, _ := mustBuild(t, func(o *BuildOptions) {
		o.Src = filepath.Join("testdata", "src-dirty.csv")
		o.Manual = ""
		o.Tranco = ""
		o.NTranco = 0
	})

	// src-dirty: one label-2 row, two unparseable phish rows, and two duplicate phish rows.
	if got := meta.Dropped["label_asing"]; got != 1 {
		t.Errorf("label_asing = %d, want 1", got)
	}
	if got := meta.Dropped["gagal_parse"]; got != 2 {
		t.Errorf("gagal_parse = %d, want 2", got)
	}
	if got := meta.Dropped["duplikat"]; got != 3 {
		t.Errorf("duplikat = %d, want 3 (2 phishing + 1 legit)", got)
	}

	rows := strings.Split(strings.TrimSpace(string(data)), "\n")[1:]
	// Only 3 survive: 1 phishing (2 duplicates) and 2 legit (1 duplicate) after the drops above.
	if len(rows) != 3 {
		t.Fatalf("kept %d rows, want 3: %v", len(rows), rows)
	}
	for _, row := range rows {
		if strings.Contains(row, "not a url") || strings.HasPrefix(row, "http://,") {
			t.Errorf("unparseable URL kept: %q", row)
		}
	}
}

// TestBuildUnknownLabel errors when a label value never appears in the source.
func TestBuildUnknownLabel(t *testing.T) {
	_, _, err := buildError(t, func(o *BuildOptions) { o.PhishValue = "7" })
	if err == nil || !strings.Contains(err.Error(), `nilai label "7"`) {
		t.Fatalf("error = %v, want a clear unknown-label error", err)
	}
}

// TestBuildUnknownColumn errors when the named column is missing.
func TestBuildUnknownColumn(t *testing.T) {
	_, _, err := buildError(t, func(o *BuildOptions) { o.URLCol = "link" })
	if err == nil || !strings.Contains(err.Error(), `kolom URL "link"`) {
		t.Fatalf("error = %v, want a clear unknown-column error", err)
	}
}

// TestBuildBadManualLabel rejects manual rows outside phishing/legit.
func TestBuildBadManualLabel(t *testing.T) {
	dir := t.TempDir()
	manual := filepath.Join(dir, "manual.csv")
	if err := os.WriteFile(manual, []byte("url,label,synthetic\nhttp://x.example/,secure,false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := buildError(t, func(o *BuildOptions) { o.Manual = manual })
	if err == nil || !strings.Contains(err.Error(), `label "secure" bukan phishing/legit`) {
		t.Fatalf("error = %v, want a manual label error", err)
	}
}

// TestBuildManualAlwaysIncluded keeps every manual row and tags synthetic ones.
func TestBuildManualAlwaysIncluded(t *testing.T) {
	meta, data, _ := mustBuild(t, func(o *BuildOptions) { o.NPhish, o.NLegit = 1, 1 })

	csvText := string(data)
	for _, url := range []string{
		"https://manual-legit.example/login",
		"https://manual-legit2.example/",
		"http://manual-phish.example/verify",
	} {
		if !strings.Contains(csvText, url) {
			t.Errorf("manual row %q missing from dataset", url)
		}
	}
	if !strings.Contains(csvText, "http://manual-phish.example/verify,phishing,manual-synthetic,true,tune") {
		t.Errorf("synthetic manual row not tagged:\n%s", csvText)
	}

	var manualRows int
	for _, c := range meta.Counts {
		if strings.HasPrefix(c.Source, "manual") {
			manualRows += c.Rows
		}
	}
	if manualRows != 3 {
		t.Errorf("manual rows = %d, want 3", manualRows)
	}
}

// TestBuildSplits checks stratification per (label, source) and a size gap of at most 1.
func TestBuildSplits(t *testing.T) {
	meta, _, _ := mustBuild(t, nil)

	type key struct{ label, source string }
	sizes := map[key][2]int{}
	for _, c := range meta.Counts {
		slot := sizes[key{c.Label, c.Source}]
		if c.Split == "tune" {
			slot[0] = c.Rows
		} else {
			slot[1] = c.Rows
		}
		sizes[key{c.Label, c.Source}] = slot
	}
	for group, slot := range sizes {
		if diff := slot[0] - slot[1]; diff > 1 || diff < -1 {
			t.Errorf("group %v split tune=%d test=%d, gap > 1", group, slot[0], slot[1])
		}
		// A group of one row cannot appear in both splits; only larger groups must.
		if slot[0]+slot[1] > 1 && (slot[0] == 0 || slot[1] == 0) {
			t.Errorf("group %v not represented in both splits: %v", group, slot)
		}
	}
	if _, ok := sizes[key{"phishing", "src"}]; !ok {
		t.Error("missing src phishing group")
	}
	if _, ok := sizes[key{"legit", "tranco"}]; !ok {
		t.Error("missing tranco legit group")
	}
}

// TestBuildTrancoRows requires the tranco source to appear as https URLs.
func TestBuildTrancoRows(t *testing.T) {
	_, data, _ := mustBuild(t, nil)
	if !strings.Contains(string(data), "https://tranco-one.example/,legit,tranco,false,") {
		t.Errorf("tranco row missing:\n%s", data)
	}
}

// TestBuildPathStats reports non-empty path share per (label, split).
func TestBuildPathStats(t *testing.T) {
	meta, _, _ := mustBuild(t, nil)
	if len(meta.Path) == 0 {
		t.Fatal("path_percent empty")
	}
	for _, p := range meta.Path {
		if p.Rows == 0 {
			continue
		}
		want := float64(p.WithPath) / float64(p.Rows) * 100
		if diff := p.Percent - want; diff > 0.01 || diff < -0.01 {
			t.Errorf("%s/%s percent = %.2f, want %.2f", p.Label, p.Split, p.Percent, want)
		}
	}
}

// TestBuildMetaInputsHashes proves every input file is hashed into the sidecar.
func TestBuildMetaInputsHashes(t *testing.T) {
	meta, _, out := mustBuild(t, nil)
	for _, name := range []string{"src", "manual", "tranco"} {
		if len(meta.Inputs[name]) != 64 {
			t.Errorf("inputs_sha256[%s] = %q, want 64 hex chars", name, meta.Inputs[name])
		}
	}
	metaFile := strings.TrimSuffix(out, ".csv") + ".meta.json"
	if _, err := os.Stat(metaFile); err != nil {
		t.Errorf("meta file missing: %v", err)
	}
}

// buildError runs Build with a mutation and returns its error.
func buildError(t *testing.T, mutate func(*BuildOptions)) (Meta, []byte, error) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "dataset.csv")
	opts := BuildOptions{
		Src:        filepath.Join("testdata", "src.csv"),
		URLCol:     "url",
		LabelCol:   "label",
		PhishValue: "0",
		LegitValue: "1",
		NPhish:     100,
		NLegit:     100,
		Seed:       42,
		Out:        out,
	}
	mutate(&opts)
	meta, err := Build(opts)
	return meta, nil, err
}
