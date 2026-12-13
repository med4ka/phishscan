package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"

	"github.com/med4ka/phishscan/dataset"
)

// buildDataset parses the flags, builds the dataset, and prints the run summary.
func buildDataset(args []string) error {
	fs := flag.NewFlagSet("dataset build", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	src := fs.String("src", "", "CSV sumber berlabel")
	urlCol := fs.String("url-col", "", "nama kolom URL di --src")
	labelCol := fs.String("label-col", "", "nama kolom label di --src")
	phishValue := fs.String("phish-value", "", "nilai label untuk phishing")
	legitValue := fs.String("legit-value", "", "nilai label untuk sah")
	tranco := fs.String("tranco", "", "CSV rank,domain tanpa header (opsional)")
	nTranco := fs.Int("n-tranco", 0, "jumlah URL sah dari --tranco")
	manual := fs.String("manual", "", "CSV manual (url,label,source,synthetic)")
	nPhish := fs.Int("n-phish", 500, "jumlah sampel phishing dari --src")
	nLegit := fs.Int("n-legit", 500, "jumlah sampel sah dari --src")
	seed := fs.Uint64("seed", 42, "seed sampling dan split")
	out := fs.String("out", "data/dataset.csv", "file dataset keluaran")

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("opsi dataset build tidak valid: %w", err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("argumen tak dikenal: %s", strings.Join(fs.Args(), " "))
	}
	for _, required := range []struct {
		name  string
		value string
	}{
		{"--src", *src},
		{"--url-col", *urlCol},
		{"--label-col", *labelCol},
		{"--phish-value", *phishValue},
		{"--legit-value", *legitValue},
	} {
		if required.value == "" {
			return errors.New("wajib: " + required.name)
		}
	}

	meta, err := dataset.Build(dataset.BuildOptions{
		Src:        *src,
		URLCol:     *urlCol,
		LabelCol:   *labelCol,
		PhishValue: *phishValue,
		LegitValue: *legitValue,
		Tranco:     *tranco,
		NTranco:    *nTranco,
		Manual:     *manual,
		NPhish:     *nPhish,
		NLegit:     *nLegit,
		Seed:       *seed,
		Out:        *out,
	})
	if err != nil {
		return err
	}

	printBuildSummary(meta, *out)
	return nil
}

// printBuildSummary shows the counts, drops, and path coverage of one build.
func printBuildSummary(meta dataset.Meta, out string) {
	fmt.Printf("dataset : %s\n", out)
	fmt.Printf("meta    : %s\n", strings.TrimSuffix(out, filepath.Ext(out))+".meta.json")
	fmt.Printf("seed    : %d\n", meta.Seed)
	fmt.Printf("jumlah  : %d baris\n", total(meta))

	fmt.Println("per (label, split, source, synthetic):")
	for _, c := range meta.Counts {
		fmt.Printf("  %-8s %-4s %-16s synthetic=%-5t %d\n", c.Label, c.Split, c.Source, c.Synthetic, c.Rows)
	}

	reasons := make([]string, 0, len(meta.Dropped))
	for reason := range meta.Dropped {
		reasons = append(reasons, reason)
	}
	sort.Strings(reasons)
	fmt.Println("dibuang:")
	for _, reason := range reasons {
		fmt.Printf("  %-12s %d\n", reason, meta.Dropped[reason])
	}

	fmt.Println("path tidak kosong per (label, split):")
	for _, p := range meta.Path {
		fmt.Printf("  %-8s %-4s %d/%d (%.2f%%)\n", p.Label, p.Split, p.WithPath, p.Rows, p.Percent)
	}
}

// total sums every row in the meta counts.
func total(meta dataset.Meta) int {
	sum := 0
	for _, c := range meta.Counts {
		sum += c.Rows
	}
	return sum
}
