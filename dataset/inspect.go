// Package dataset inspects and builds the evaluation dataset from CSV sources.
package dataset

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

// inspectRows is how many leading data rows feed the low-cardinality summary.
const inspectRows = 10000

// Inspect writes columns, first rows, row count, and low-cardinality values to w.
func Inspect(in io.Reader, w io.Writer) error {
	r := csv.NewReader(in)
	r.FieldsPerRecord = -1

	header, err := r.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("CSV kosong")
		}
		return fmt.Errorf("baca header: %w", err)
	}
	// Strip the UTF-8 BOM so the first column name can be matched by name.
	header[0] = strings.TrimPrefix(header[0], "\ufeff")

	fmt.Fprintf(w, "kolom: %d\n", len(header))
	for i, name := range header {
		fmt.Fprintf(w, "  [%d] %s\n", i, name)
	}

	counts := make([]map[string]int, len(header))
	for i := range counts {
		counts[i] = make(map[string]int)
	}

	var sample [][]string
	total := 0
	for {
		row, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("baca baris %d: %w", total+2, err)
		}
		if len(sample) < 3 {
			sample = append(sample, row)
		}
		if total < inspectRows {
			for i := range counts {
				value := ""
				if i < len(row) {
					value = row[i]
				}
				counts[i][value]++
			}
		}
		total++
	}

	fmt.Fprintf(w, "baris data: %d\n", total)
	fmt.Fprintf(w, "3 baris pertama:\n")
	for i, row := range sample {
		if i == 3 {
			break
		}
		fmt.Fprintf(w, "  %d. %v\n", i+1, row)
	}

	fmt.Fprintf(w, "nilai unik (<= 5) per kolom dari %d baris pertama:\n", min(total, inspectRows))
	printed := false
	for i, name := range header {
		if len(counts[i]) == 0 || len(counts[i]) > 5 {
			continue
		}
		printed = true
		fmt.Fprintf(w, "  [%d] %s\n", i, name)
		for _, value := range sortedValues(counts[i]) {
			fmt.Fprintf(w, "    %q: %d\n", value, counts[i][value])
		}
	}
	if !printed {
		fmt.Fprintln(w, "  (tidak ada)")
	}
	return nil
}

// sortedValues returns map keys ordered by count desc then value asc.
func sortedValues(counts map[string]int) []string {
	values := make([]string, 0, len(counts))
	for value := range counts {
		values = append(values, value)
	}
	sort.Slice(values, func(i, j int) bool {
		if counts[values[i]] != counts[values[j]] {
			return counts[values[i]] > counts[values[j]]
		}
		return values[i] < values[j]
	})
	return values
}
