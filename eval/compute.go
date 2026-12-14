package eval

import (
	"fmt"
	"os"
	"slices"

	"github.com/med4ka/phishscan/engine"
)

// Dataset is a dataset CSV parsed once and kept in memory.
type Dataset struct {
	sha  string
	rows []record
}

// LoadDataset reads path once and parses every row of the dataset CSV.
func LoadDataset(path string) (*Dataset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("baca dataset %q: %w", path, err)
	}
	rows, err := readDataset(data, "all")
	if err != nil {
		return nil, err
	}
	return &Dataset{sha: sha256Hex(data), rows: rows}, nil
}

// Len returns the number of rows in the whole dataset.
func (d *Dataset) Len() int { return len(d.rows) }

// Rows returns the number of rows in one split.
func (d *Dataset) Rows(split string) int {
	if split == "all" {
		return len(d.rows)
	}
	n := 0
	for _, row := range d.rows {
		if row.split == split {
			n++
		}
	}
	return n
}

// Compute scores one split under cfg and returns the report without writing any file.
func (d *Dataset) Compute(name, split string, cfg engine.Config, includeSynthetic bool) (Report, error) {
	if split != "tune" && split != "test" && split != "all" {
		return Report{}, fmt.Errorf("split %q harus tune, test, atau all", split)
	}
	rows := d.rows
	if split != "all" {
		rows = slices.DeleteFunc(slices.Clone(d.rows), func(row record) bool { return row.split != split })
	}
	report, _ := score(name, split, d.sha, cfg, rows, includeSynthetic)
	return report, nil
}
