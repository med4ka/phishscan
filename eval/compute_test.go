package eval

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/med4ka/phishscan/engine"
)

// TestComputeMatchesRun checks the no-write path returns exactly the report Run writes.
func TestComputeMatchesRun(t *testing.T) {
	want, _ := run(t, Options{Dataset: "testdata/metrics.csv", Split: "tune", Name: "parity", OutDir: t.TempDir()})
	ds, err := LoadDataset("testdata/metrics.csv")
	if err != nil {
		t.Fatalf("LoadDataset() error = %v", err)
	}
	got, err := ds.Compute("parity", "tune", want.Config, false)
	if err != nil {
		t.Fatalf("Compute() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Compute() = %+v, ingin %+v", got, want)
	}
}

// TestComputeSplitFilter checks Compute keeps only the requested split.
func TestComputeSplitFilter(t *testing.T) {
	ds, err := LoadDataset("testdata/split-test.csv")
	if err != nil {
		t.Fatalf("LoadDataset() error = %v", err)
	}
	cfg, err := engine.DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error = %v", err)
	}
	if got := ds.Rows("test"); got == 0 || got != ds.Len() {
		t.Errorf("baris test = %d dari %d, ingin semua", got, ds.Len())
	}
	if _, err := ds.Compute("x", "semua", cfg, false); err == nil {
		t.Error("split tidak valid tidak ditolak")
	}
}

// BenchmarkComputeAll times one full scoring pass over the whole dataset.
func BenchmarkComputeAll(b *testing.B) {
	ds, err := LoadDataset(filepath.Join("..", "data", "dataset.csv"))
	if err != nil {
		b.Skipf("dataset tidak tersedia: %v", err)
	}
	cfg, err := engine.DefaultConfig()
	if err != nil {
		b.Fatalf("DefaultConfig() error = %v", err)
	}
	b.Logf("dataset %d baris", ds.Len())
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ds.Compute("bench", "all", cfg, false); err != nil {
			b.Fatalf("Compute() error = %v", err)
		}
	}
}
