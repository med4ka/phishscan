package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/med4ka/phishscan/tune"
)

// tuneCommand parses the flags and runs the weight and threshold search.
func tuneCommand(args []string) error {
	fs := flag.NewFlagSet("tune", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	datasetPath := fs.String("dataset", "data/dataset.csv", "file dataset CSV")
	name := fs.String("name", "", "nama run tuning")
	disableRaw := fs.String("disable", "", "fitur yang dimatikan, mis. F08,F10")
	maxFPR := fs.Float64("max-fpr", 0.02, "batas FPR pada mode strict")
	folds := fs.Int("folds", 5, "jumlah fold cross-validation")
	seed := fs.Uint64("seed", 42, "seed pencarian dan fold")
	out := fs.String("out", "", "file config JSON keluaran")
	baseConfig := fs.String("base-config", "", "file config awal; hanya bobot dan threshold dicari")

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("opsi tune tidak valid: %w", err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("argumen tak dikenal: %s", strings.Join(fs.Args(), " "))
	}
	if *name == "" {
		return errors.New("--name wajib diisi")
	}

	configOut := *out
	if configOut == "" {
		configOut = filepath.Join("data", "configs", *name+".json")
	}
	reportOut := filepath.Join("data", "eval", *name+".search.json")

	_, err := tune.Run(tune.Options{
		Dataset:    *datasetPath,
		Name:       *name,
		Disable:    splitList(*disableRaw),
		MaxFPR:     *maxFPR,
		Folds:      *folds,
		Seed:       *seed,
		ConfigOut:  configOut,
		ReportOut:  reportOut,
		BaseConfig: *baseConfig,
	}, os.Stdout)
	return err
}

// splitList turns a comma-separated flag value into trimmed entries.
func splitList(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
