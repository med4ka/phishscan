package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/med4ka/phishscan/eval"
)

// ablateCommand parses the flags and runs one feature ablation.
func ablateCommand(args []string) error {
	fs := flag.NewFlagSet("ablate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	datasetPath := fs.String("dataset", "data/dataset.csv", "file dataset CSV")
	split := fs.String("split", "tune", "hanya tune yang diizinkan")
	configPath := fs.String("config", "", "file config JSON")
	name := fs.String("name", "", "nama run ablasi")
	outDir := fs.String("out-dir", "data/eval", "folder keluaran JSON")

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("opsi ablate tidak valid: %w", err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("argumen tak dikenal: %s", strings.Join(fs.Args(), " "))
	}
	if *name == "" {
		return errors.New("--name wajib diisi")
	}
	if *configPath == "" {
		return errors.New("--config wajib diisi")
	}

	_, err := eval.Ablate(eval.AblationOptions{
		Dataset:    *datasetPath,
		Split:      *split,
		ConfigPath: *configPath,
		Name:       *name,
		OutDir:     *outDir,
	}, os.Stdout)
	return err
}
