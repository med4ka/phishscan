package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/med4ka/phishscan/eval"
)

// evalCommand parses the flags and runs one evaluation.
func evalCommand(args []string) error {
	fs := flag.NewFlagSet("eval", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	datasetPath := fs.String("dataset", "data/dataset.csv", "file dataset CSV")
	split := fs.String("split", "test", "tune, test, atau all")
	name := fs.String("name", "", "nama run evaluasi")
	configPath := fs.String("config", "", "file config JSON (default: bawaan)")
	includeSynthetic := fs.Bool("include-synthetic", false, "ikutkan baris synthetic di metrik utama")
	final := fs.Bool("final", false, "izinkan menulis daftar error untuk split test/all")
	outDir := fs.String("out-dir", "data/eval", "folder keluaran JSON dan errors.csv")

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("opsi eval tidak valid: %w", err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("argumen tak dikenal: %s", strings.Join(fs.Args(), " "))
	}
	if *name == "" {
		return fmt.Errorf("--name wajib diisi")
	}

	_, err := eval.Run(eval.Options{
		Dataset:          *datasetPath,
		Split:            *split,
		Name:             *name,
		ConfigPath:       *configPath,
		IncludeSynthetic: *includeSynthetic,
		Final:            *final,
		OutDir:           *outDir,
	}, os.Stdout)
	return err
}
